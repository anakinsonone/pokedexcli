package commands

import "fmt"

func commandHelp(cfg *Config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, name := range cfg.CommandNames() {
		command := cfg.Commands[name]
		fmt.Printf("%s: %s\n", command.Name, command.Description)
	}
	return nil
}
