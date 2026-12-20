package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

func cleanInput(text string) []string {
	cleaned := strings.ToLower(text)
	return strings.Fields(cleaned)
}

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

var availableCommands map[string]cliCommand

func init() {
	availableCommands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
	}
}

// commandNames returns the registered command names in a stable order so
// output (like the help text) is deterministic.
func commandNames() []string {
	names := make([]string, 0, len(availableCommands))
	for name := range availableCommands {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Fprintln(os.Stderr, "Error reading input:", err)
			}
			return
		}
		input := scanner.Text()
		cleaned := cleanInput(input)
		if len(cleaned) == 0 {
			continue
		}

		command, ok := availableCommands[cleaned[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		if err := command.callback(); err != nil {
			fmt.Println(err)
		}
	}
}
