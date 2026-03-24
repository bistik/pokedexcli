package main

import (
	"time"

	"github.com/bistik/pokedexcli/internal/pokeapi"
	"github.com/bistik/pokedexcli/internal/pokecache"
)

func main() {
	cache := pokecache.NewCache(60 * time.Second)
	client := pokeapi.NewClient(30*time.Second, cache)

	cfg := config{
		pokeapiClient: client,
	}

	startRepl(&cfg)
}
