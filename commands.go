package main

import (
	"fmt"
	"os"

	"github.com/hmonwutt/pokedexcli/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*Config) error
}

type PowerType struct {
	Type string
}

type Config struct {
	Client            pokecache.Client
	Previous          string
	Next              string
	baseURL           string
	resourceSepcifier string
	pokedex           Pokedex
}

func makeCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the programme.",
			callback:    commandExit,
		},

		"help": {
			name:        "help",
			description: "Display a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Display 20 major areas in pokemon world",
			callback:    commandMap,
		},

		"bmap": {
			name:        "bmap",
			description: "Display previous 20 major areas in pokemon world",
			callback:    commandBMap,
		},

		"explore": {
			name:        "explore",
			description: "Display a lst of all pokemons located in the area",
			callback:    commandExplore,
		},

		"catch": {
			name:        "catch",
			description: "catch a pokemon",
			callback:    commandCatch,
		},

		"inspect": {
			name:        "inspect",
			description: "Inspect the pokemon",
			callback:    commandInspect,
		},

		"pokedex": {
			name:        "pokedex",
			description: "Show your pokedex",
			callback:    commandShowPokedex,
		},
	}
}

func commandShowPokedex(cfg *Config) error {
	fmt.Println("Your Pokedex: ")
	pokedex := cfg.pokedex
	for _, pokemon := range pokedex {
		fmt.Printf(" - %s\n", pokemon.Name)
	}
	return nil
}

func commandCatch(cfg *Config) error {
	pokemonName := cfg.resourceSepcifier
	client := cfg.Client
	pokedex := cfg.pokedex
	URL := cfg.baseURL
	fullURL := URL + "/pokemon/" + pokemonName
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	caught, pokemon, _ := catchPokemon(fullURL, client)

	if caught {
		pokedex[pokemonName] = pokemon
		fmt.Printf("%s was caught!\n", pokemonName)
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}
	return nil
}

func printPokemon(pokemon Pokemon) {
	fmt.Println("implement printing pokemon details")
	fmt.Printf("Name: %s\n", pokemon.Name)

	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	for key, val := range pokemon.Stats {
		fmt.Printf(" -%s: %d\n", key, val)
	}
	fmt.Println("Types")
	for _, t := range pokemon.Types {
		fmt.Printf(" -%s\n", t)
	}
}

func commandInspect(cfg *Config) error {
	caughtPokemons := cfg.pokedex
	targetPokemon := cfg.resourceSepcifier
	isCaught := false
	for _, caughtPokemon := range caughtPokemons {
		if caughtPokemon.Name == targetPokemon {
			printPokemon(caughtPokemon)
			isCaught = true
			break
		}
	}
	if !isCaught {
		fmt.Println(targetPokemon + " is not in your pokedex")
	}
	return nil
}

func commandExit(cfg *Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *Config) error {
	commands := makeCommands()
	fmt.Printf("Welcome to the Pokedex! \nUsage:\n\n")
	for i := range commands {
		fmt.Printf("%s: %s\n", commands[i].name, commands[i].description)
	}
	return nil
}

func commandMap(cfg *Config) error {
	url := cfg.Next
	if url == "" {
		url = cfg.baseURL + "/location-area"
	}
	mapInfo, err := getLocations(url, cfg.Client)
	if err != nil {
		return err
	}
	cfg.Previous = mapInfo.PreviousPage
	cfg.Next = mapInfo.NextPage
	var locations []string
	for _, location := range mapInfo.Locations {
		locations = append(locations, location.Name)
	}
	printList(locations)
	return nil
}

func commandBMap(cfg *Config) error {
	url := cfg.Previous
	if url == "" {
		fmt.Println("You are on the first page")
		return nil
	}
	mapInfo, err := getLocations(url, cfg.Client)
	if err != nil {
		return err
	}
	cfg.Previous = mapInfo.PreviousPage
	cfg.Next = mapInfo.NextPage
	var locations []string
	for _, location := range mapInfo.Locations {
		locations = append(locations, location.Name)
	}
	printList(locations)
	return nil
}

func commandExplore(cfg *Config) error {
	baseURL := cfg.baseURL
	resource := cfg.resourceSepcifier
	url := fmt.Sprintf("%s/location-area/%s", baseURL, resource)
	fmt.Println(url)
	pokemons, err := getPokemonsInArea(url, cfg.Client)
	if err != nil {
		return err
	}
	printList(pokemons)
	return nil
}

func printList[T any](list []T) {
	for _, x := range list {
		fmt.Println(x)
	}
}
