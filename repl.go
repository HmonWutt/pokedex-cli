package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/hmonwutt/pokedexcli/internal/pokecache"
)

func cleanInput(text string) []string {
	splited := strings.Split(text, " ")
	newText := []string{}
	for _, each := range splited {
		trimmed := strings.Trim(each, " ")
		if trimmed != "" {
			newText = append(newText, strings.ToLower(trimmed))
		}
	}

	return newText
}

func startRepl() {
	interval := 5 * time.Second
	client := pokecache.NewClient(interval)
	pokedex := Pokedex{}
	cfg := Config{client, "", "", "https://pokeapi.co/api/v2", "", pokedex}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("error")
			}
			break
		}
		text := scanner.Text()
		cleanedText := cleanInput(text)
		commands := makeCommands()
		var command string
		if len(cleanedText) < 1 {
			fmt.Println("Command can't be empty!")
			continue
		}
		command = cleanedText[0]
		if len(cleanedText) == 2 {
			cfg.resourceSepcifier = cleanedText[1]
		}
		commandHandler, ok := commands[command]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		if err := commandHandler.callback(&cfg); err != nil {
			fmt.Println("Error: ", err)
		}

	}
}
