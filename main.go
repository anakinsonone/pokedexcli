package main

import "github.com/anakinsonone/pokedexcli/internal/commands"

func main() {
	cfg := commands.NewConfig()
	startRepl(cfg)
}
