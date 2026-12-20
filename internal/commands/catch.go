package commands

import (
	"fmt"
	"math/rand"

	"github.com/anakinsonone/pokedexcli/internal/pokeapi"
)

func commandCatch(cfg *Config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("catch requires a pokemon name")
	}

	name := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	pokemon, err := pokeapi.GetPokemon(name)
	if err != nil {
		return err
	}

	// Higher base experience means a lower chance to catch.
	// base 50 -> 50%, base 100 -> 33%, base 300 -> 14%.
	chance := 1.0 / (1.0 + float64(pokemon.BaseExperience)/50.0)
	if rand.Float64() < chance {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		if cfg.Pokedex == nil {
			cfg.Pokedex = make(map[string]pokeapi.Pokemon)
		}
		cfg.Pokedex[pokemon.Name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}
	return nil
}
