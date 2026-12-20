package commands

import (
	"fmt"

	"github.com/anakinsonone/pokedexcli/internal/pokeapi"
)

func commandExplore(cfg *Config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("explore requires a location area name")
	}

	areaName := args[0]
	fmt.Printf("Exploring %s...\n", areaName)

	area, err := pokeapi.GetLocationArea(areaName)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, encounter := range area.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}
	return nil
}
