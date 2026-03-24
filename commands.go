package main

import (
	"fmt"
	"os"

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
