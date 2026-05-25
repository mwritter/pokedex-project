package main

import (
	"fmt"
	"math/rand"
	"os"
)

type config struct {
	Next     string
	Previous string
	Args     []string
}

type cliCommand struct {
	name        string
	description string
	callback    func(config *config) error
}

var commands map[string]cliCommand

func init() {
	commands = map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Display a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Display the next 20 maps",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display the previous 20 maps",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore",
			description: "Display location details",
			callback:    commandExploreLocationArea,
		},
		"catch": {
			name:        "catch",
			description: "Try to catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect pokemon in Pokedex",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Show all pokemon in Pokedex",
			callback:    commandPokedex,
		},
	}
}

func printCommands() {
	for _, c := range commands {
		fmt.Printf("%s: %s\n", c.name, c.description)
	}
	fmt.Printf("\n")
}

func mapNext(url string, config *config) error {
	locationAreaResponse, err := getLoactionArea(url)
	if err != nil {
		return err
	}

	for _, l := range locationAreaResponse.Results {
		fmt.Println(l.Name)
	}

	config.Next = locationAreaResponse.Next
	config.Previous = locationAreaResponse.Previous

	return nil
}

func commandExit(config *config) error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Printf("Usage:\n\n")

	printCommands()

	return nil
}

func commandMap(config *config) error {
	return mapNext(config.Next, config)
}

func commandMapBack(config *config) error {
	if config.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	return mapNext(config.Previous, config)
}

func commandExploreLocationArea(config *config) error {
	if len(config.Args) < 1 {
		return fmt.Errorf("Provide an area to explore\n")
	}

	areaName := config.Args[0]

	locationAreaResponse, err := getLocationAreaDetails(areaName)

	if err != nil {
		return err
	}

	for _, e := range locationAreaResponse.PokemonEncounters {
		fmt.Printf(" - %s\n", e.Pokemon.Name)
	}

	return nil
}

func commandCatch(config *config) error {
	if len(config.Args) < 1 {
		return fmt.Errorf("Provide a Pokemon to catch")
	}

	pokemonName := config.Args[0]

	// fetch info about pokemon
	pokemonResponse, err := getPokemon(pokemonName)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonResponse.Name)

	const maxBaseExp = 340.0 // tune to ~highest base_experience you care about
	catchChance := 1.0 - float64(pokemonResponse.BaseExp)/maxBaseExp
	if catchChance < 0.05 {
		catchChance = 0.05 // optional floor so legendaries aren't impossible
	}
	success := rand.Float64() < catchChance

	if !success {
		fmt.Printf("%s escaped!\n", pokemonResponse.Name)
		return nil
	}

	PokedexMemory[pokemonResponse.Name] = pokemonResponse.Pokemon
	fmt.Printf("%s was caught!\n", pokemonResponse.Name)

	return nil
}

func commandInspect(config *config) error {
	if len(config.Args) < 1 {
		return fmt.Errorf("Provide a Pokemon to inspect")
	}

	pokemonName := config.Args[0]

	pokemon, ok := PokedexMemory[pokemonName]

	if !ok {
		return fmt.Errorf("you have not caught that pokemon\n")
	}

	fmt.Printf("Name: %s\nHeight: %d\nWidth: %d\n", pokemon.Name, pokemon.Height, pokemon.Width)

	fmt.Println("Stat:")
	for _, stat := range pokemon.Stats {
		fmt.Printf(" -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println()

	return nil
}

func commandPokedex(config *config) error {
	if len(PokedexMemory) == 0 {
		fmt.Println("You don't have any pokemon info yet.")
	}

	for key := range PokedexMemory {
		fmt.Printf(" - %s\n", key)
	}

	return nil
}
