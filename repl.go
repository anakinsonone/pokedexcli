package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/anakinsonone/pokedexcli/internal/pokeapi"
)

type config struct {
	commands        map[string]cliCommand
	nextLocationURL string
	prevLocationURL string
	pokedex         map[string]pokeapi.Pokemon
}

func cleanInput(text string) []string {
	cleaned := strings.ToLower(text)
	return strings.Fields(cleaned)
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

// commandNames returns the registered command names in a stable order so
// output (like the help text) is deterministic.
func (cfg *config) commandNames() []string {
	names := make([]string, 0, len(cfg.commands))
	for name := range cfg.commands {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func startRepl(cfg *config) {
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

		command, ok := cfg.commands[cleaned[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		if err := command.callback(cfg, cleaned[1:]...); err != nil {
			fmt.Println(err)
		}
	}
}
