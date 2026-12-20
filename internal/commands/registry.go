package commands

func registry() map[string]Command {
	return map[string]Command{
		"catch": {
			Name:        "catch",
			Description: "Catch a Pokemon",
			Callback:    commandCatch,
		},
		"exit": {
			Name:        "exit",
			Description: "Exit the Pokedex",
			Callback:    commandExit,
		},
		"explore": {
			Name:        "explore",
			Description: "Explore a location area",
			Callback:    commandExplore,
		},
		"help": {
			Name:        "help",
			Description: "Displays a help message",
			Callback:    commandHelp,
		},
		"inspect": {
			Name:        "inspect",
			Description: "Inspect a caught Pokemon",
			Callback:    commandInspect,
		},
		"map": {
			Name:        "map",
			Description: "Displays the names of 20 location areas",
			Callback:    commandMap,
		},
		"mapb": {
			Name:        "mapb",
			Description: "Displays the previous 20 location areas",
			Callback:    commandMapb,
		},
		"pokedex": {
			Name:        "pokedex",
			Description: "List all caught Pokemon",
			Callback:    commandPokedex,
		},
	}
}
