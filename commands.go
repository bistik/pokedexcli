package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"

	"github.com/bistik/pokedexcli/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "List all locations. It will return the next page if there is one available",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "List all locations. It will return the previous page if there is one available",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore",
			description: "Explore an area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a pokemon",
			callback:    commandCatch,
		},
	}
}

func commandExit(cfg *config, _ []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, _ []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}

func commandMap(cfg *config, _ []string) error {
	url := pokeapi.GetLocationsURL()
	if cfg.nextLocationsURL != nil {
		url = *cfg.nextLocationsURL
	}
	locations, err := cfg.pokeapiClient.GetLocations(url)
	if err != nil {
		return err
	}
	cfg.nextLocationsURL = locations.Next
	cfg.prevLocationsURL = locations.Previous
	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}
	return nil
}

func commandMapB(cfg *config, _ []string) error {
	url := pokeapi.GetLocationsURL()
	if cfg.prevLocationsURL != nil {
		url = *cfg.prevLocationsURL
	}
	locations, err := cfg.pokeapiClient.GetLocations(url)
	if err != nil {
		return err
	}
	cfg.nextLocationsURL = locations.Next
	cfg.prevLocationsURL = locations.Previous
	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}
	return nil
}

func commandExplore(cfg *config, args []string) error {
	url := pokeapi.GetExploreURL(args)
	locationArea, err := cfg.pokeapiClient.GetLocationArea(url)
	if err != nil {
		return err
	}
	for _, encounter := range locationArea.PokemonEncounters {
		fmt.Println(" - ", encounter.Pokemon.Name)
	}
	return nil
}

func commandCatch(cfg *config, args []string) error {
	pokemonName := strings.Join(args, "")
	url := pokeapi.GetPokemonURL(pokemonName)
	pokemon, err := cfg.pokeapiClient.GetPokemon(url)
	if err != nil {
		return err
	}
	baseChance := 150 - pokemon.BaseExperience
	if baseChance < 20 {
		baseChance = 20
	}
	attempts, ok := cfg.catchAttempts[pokemonName]
	if !ok {
		attempts = 0
	}
	chance := baseChance + attempts*15
	if chance > 90 {
		chance = 90
	}
	roll := rand.IntN(100)
	caught := roll < chance
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	if caught {
		// reset attempts
		fmt.Println(pokemonName, "was caught!")
		delete(cfg.catchAttempts, pokemonName)
		cfg.caughtPokemon = append(cfg.caughtPokemon, pokemonName)
		return nil
	}
	// add attempts
	fmt.Println(pokemonName, "escaped!")
	cfg.catchAttempts[pokemonName]++
	return nil
}
