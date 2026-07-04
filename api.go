package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"

	"github.com/hmonwutt/pokedexcli/internal/pokecache"
)

type PokemonsInArea struct {
	All []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonEncounter struct {
	Pokemon PokemonRetrived `json:"pokemon"`
}

type PokemonRetrived struct {
	Name   string    `json:"name"`
	Height int       `json:"height"`
	Weight int       `json:"weight"`
	Stats  []StatBox `json:"stats"`
	BaseEx int       `json:"base_experience"`
	Types  []TypeBox `json:"types"`
}
type Pokemon struct {
	Name   string
	Height int
	Weight int
	Stats  map[string]int
	Types  []string
	BaseEx int
}
type Stat struct {
	Name string `json:"name"`
}

type StatBox struct {
	BaseStat int  `json:"base_stat"`
	Stat     Stat `json:"stat"`
}
type LocationsResponse struct {
	Count        int      `json:"count"`
	NextPage     string   `json:"next"`
	PreviousPage string   `json:"previous"`
	Results      []Result `json:"results"`
}

type Result struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Location struct {
	Name string
}

type TypeBox struct {
	Type `json:"type"`
}
type Type struct {
	Name string `json:"name"`
}
type Map struct {
	Locations    []Location
	PreviousPage string
	NextPage     string
}
type Pokedex map[string]Pokemon

func catchPokemon(url string, client pokecache.Client) (bool, Pokemon, error) {
	data, ok := client.Cache.Get(url)
	if !ok {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return false, Pokemon{}, err
		}
		req.Header.Add("Content-Type", "application/json")
		res, err := client.HTTPClient.Do(req)
		if err != nil {
			return false, Pokemon{}, err
		}
		defer res.Body.Close()
		data, err = io.ReadAll(res.Body)
		if err != nil {
			return false, Pokemon{}, err
		}
		client.Cache.Add(url, data)
	}
	var response PokemonRetrived
	err := json.Unmarshal(data, &response)
	if err != nil {
		return false, Pokemon{}, err
	}
	caught := rand.Intn(response.BaseEx)
	// caught = 0 //test catching a pokemon
	if caught != 0 {
		return false, Pokemon{}, nil
	}
	var pokemon Pokemon
	stats := map[string]int{}
	for _, stat := range response.Stats {
		name := stat.Stat.Name
		num := stat.BaseStat
		stats[name] = num
	}
	var types []string
	for _, t := range response.Types {
		types = append(types, t.Name)
	}
	pokemon.Name = response.Name
	pokemon.Height = response.Height
	pokemon.Weight = response.Weight
	pokemon.Stats = stats
	pokemon.Types = types
	return true, pokemon, nil
}

func getPokemonsInArea(url string, client pokecache.Client) ([]string, error) {
	data, ok := client.Cache.Get(url)
	if !ok {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return []string{}, err
		}
		req.Header.Add("Content-Type", "application/json")
		res, err := client.HTTPClient.Do(req)
		if err != nil {
			return []string{}, err
		}

		defer res.Body.Close()
		data, err = io.ReadAll(res.Body)
		if err != nil {
			return []string{}, err
		}
		client.Cache.Add(url, data)
	}
	// fmt.Println(string(data))
	var pokemonsInArea PokemonsInArea
	err := json.Unmarshal(data, &pokemonsInArea)
	if err != nil {
		fmt.Println("Error decoding response", err)
		return []string{}, err
	}
	var pokemonNames []string
	for _, pokemon := range pokemonsInArea.All {
		pokemonNames = append(pokemonNames, pokemon.Pokemon.Name)
	}
	return pokemonNames, nil
}

func getLocations(url string, c pokecache.Client) (Map, error) {
	data, ok := c.Cache.Get(url)

	if !ok {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return Map{}, err
		}
		req.Header.Add("Content-Type", "application/json")
		res, err := c.HTTPClient.Do(req)
		if err != nil {
			return Map{}, err
		}
		defer res.Body.Close()
		data, err = io.ReadAll(res.Body)
		if err != nil {
			return Map{}, err
		}
		c.Cache.Add(url, data)

	}
	var response LocationsResponse
	err := json.Unmarshal(data, &response)
	if err != nil {
		fmt.Println("Error decoding response", err)
		return Map{}, err
	}
	var locations []Location
	for _, location := range response.Results {
		locations = append(locations, Location{location.Name})
	}
	return Map{locations, response.PreviousPage, response.NextPage}, nil
}

func logResources(resources LocationsResponse) {
	for _, resource := range resources.Results {
		jsonResource, err := json.Marshal(resource)
		if err != nil {
			fmt.Println("Error marshalling resource:", err)
			continue
		}
		fmt.Printf(" - %s\n", jsonResource)
	}
}
