package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (client *Client) GetPokemon(url string) (Pokemon, error) {
	var dat []byte
	pokemon := Pokemon{}
	if val, ok := client.cache.Get(url); ok {
		dat = val
	} else {
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return Pokemon{}, err
		}

		res, err := client.httpClient.Do(req)
		if err != nil {
			return Pokemon{}, err
		}
		defer res.Body.Close()

		dat, err = io.ReadAll(res.Body)
		if err != nil {
			return Pokemon{}, err
		}
		client.cache.Add(url, dat)
	}

	err := json.Unmarshal(dat, &pokemon)
	if err != nil {
		return Pokemon{}, err
	}

	return pokemon, nil
}

func GetPokemonURL(pokemonName string) string {
	return baseURL + "/pokemon/" + pokemonName
}
