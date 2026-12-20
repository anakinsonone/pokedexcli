package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/anakinsonone/pokedexcli/internal/commands"
)

func cleanInput(text string) []string {
	cleaned := strings.ToLower(text)
	return strings.Fields(cleaned)
}

func startRepl(cfg *commands.Config) {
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

		command, ok := cfg.Commands[cleaned[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		if err := command.Callback(cfg, cleaned[1:]...); err != nil {
			fmt.Println(err)
		}
	}
}
