package main

import "github.com/bistik/pokedexcli/internal/pokeapi"

type config struct {
	pokeapiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
	catchAttempts    map[string]int
	caughtPokemon    map[string]pokeapi.Pokemon
}
