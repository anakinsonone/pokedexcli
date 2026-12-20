package commands

import (
	"sort"

	"github.com/anakinsonone/pokedexcli/internal/pokeapi"
)

// Command describes a single REPL command.
type Command struct {
	Name        string
	Description string
	Callback    func(*Config, ...string) error
}

// Config holds state shared by the REPL and its commands.
type Config struct {
	Commands        map[string]Command
	NextLocationURL string
	PrevLocationURL string
	Pokedex         map[string]pokeapi.Pokemon
}

// NewConfig builds a Config with the command registry and an empty Pokedex.
func NewConfig() *Config {
	return &Config{
		Commands: registry(),
		Pokedex:  make(map[string]pokeapi.Pokemon),
	}
}

// CommandNames returns the registered command names in a stable order so
// output (like the help text) is deterministic.
func (cfg *Config) CommandNames() []string {
	names := make([]string, 0, len(cfg.Commands))
	for name := range cfg.Commands {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
