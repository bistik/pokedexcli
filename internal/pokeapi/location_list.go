package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (client *Client) GetLocations(url string) (Locations, error) {
	var dat []byte
	locations := Locations{}
	if val, ok := client.cache.Get(url); ok {
		dat = val
	} else {
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return Locations{}, err
		}

		res, err := client.httpClient.Do(req)
		if err != nil {
			return Locations{}, err
		}
		defer res.Body.Close()

		dat, err = io.ReadAll(res.Body)
		if err != nil {
			return Locations{}, err
		}
		client.cache.Add(url, dat)
	}

	err := json.Unmarshal(dat, &locations)
	if err != nil {
		return Locations{}, err
	}

	return locations, nil
}

func GetLocationsURL() string {
	return baseURL + "/location-area"
}
