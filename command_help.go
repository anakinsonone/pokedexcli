package main

import "fmt"

func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, name := range cfg.commandNames() {
		command := cfg.commands[name]
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return nil
}
