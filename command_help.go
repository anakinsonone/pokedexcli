package main

import "fmt"

func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, name := range commandNames() {
		command := availableCommands[name]
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return nil
}
