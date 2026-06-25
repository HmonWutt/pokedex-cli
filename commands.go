package main

import (
	"fmt"
	"os"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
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
	}
}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	commands := makeCommands()
	fmt.Printf("Welcome to the Pokedex! \nUsage:\n\n")
	for i := range commands {
		fmt.Printf("%s: %s\n", commands[i].name, commands[i].description)
	}
	return nil
}
