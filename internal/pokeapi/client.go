package pokeapi

import (
	"net/http"
	"time"

	"github.com/bistik/pokedexcli/internal/pokecache"
)

type Client struct {
	httpClient http.Client
	cache      *pokecache.Cache
}

func NewClient(timeout time.Duration, cache *pokecache.Cache) Client {
	client := http.Client{Timeout: timeout}
	return Client{
		httpClient: client,
		cache:      cache,
	}
}
