package commands

import (
	"fmt"

	"github.com/anakinsonone/pokedexcli/internal/pokeapi"
)

func stringValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func displayLocationAreas(cfg *Config, pageURL string) error {
	data, err := pokeapi.GetLocationAreas(pageURL)
	if err != nil {
		return err
	}

	cfg.NextLocationURL = stringValue(data.Next)
	cfg.PrevLocationURL = stringValue(data.Previous)

	for _, area := range data.Results {
		fmt.Println(area.Name)
	}
	return nil
}

func commandMap(cfg *Config, args ...string) error {
	return displayLocationAreas(cfg, cfg.NextLocationURL)
}
