package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

func (client *Client) GetLocationArea(url string) (LocationArea, error) {
	var dat []byte
	locationArea := LocationArea{}
	if val, ok := client.cache.Get(url); ok {
		dat = val
	} else {
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return LocationArea{}, err
		}

		res, err := client.httpClient.Do(req)
		if err != nil {
			return LocationArea{}, err
		}
		defer res.Body.Close()

		dat, err = io.ReadAll(res.Body)
		if err != nil {
			return LocationArea{}, err
		}
		client.cache.Add(url, dat)
	}

	err := json.Unmarshal(dat, &locationArea)
	if err != nil {
		return LocationArea{}, err
	}

	return locationArea, nil
}

func GetExploreURL(args []string) string {
	return baseURL + "/location-area/" + strings.Join(args, "")
}
