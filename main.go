package main

import "github.com/anakinsonone/pokedexcli/internal/pokeapi"

func main() {
	cfg := &config{
		pokedex: make(map[string]pokeapi.Pokemon),
		commands: map[string]cliCommand{
			"catch": {
				name:        "catch",
				description: "Catch a Pokemon",
				callback:    commandCatch,
			},
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
			"explore": {
				name:        "explore",
				description: "Explore a location area",
				callback:    commandExplore,
			},
			"help": {
				name:        "help",
				description: "Displays a help message",
				callback:    commandHelp,
			},
			"inspect": {
				name:        "inspect",
				description: "Inspect a caught Pokemon",
				callback:    commandInspect,
			},
			"map": {
				name:        "map",
				description: "Displays the names of 20 location areas",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Displays the previous 20 location areas",
				callback:    commandMapb,
			},
			"pokedex": {
				name:        "pokedex",
				description: "List all caught Pokemon",
				callback:    commandPokedex,
			},
		},
	}
	startRepl(cfg)
}
