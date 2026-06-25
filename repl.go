package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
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
		command := cleanedText[0]
		if len(command) > 0 {
			commandHandler, ok := commands[command]
			if !ok {
				fmt.Println("Unknown command")
				continue
			}
			if err := commandHandler.callback(); err != nil {
				fmt.Println("Error: ", err)
			}
		}

	}
}
