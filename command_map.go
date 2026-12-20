package main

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

func displayLocationAreas(cfg *config, pageURL string) error {
	data, err := pokeapi.GetLocationAreas(pageURL)
	if err != nil {
		return err
	}

	cfg.nextLocationURL = stringValue(data.Next)
	cfg.prevLocationURL = stringValue(data.Previous)

	for _, area := range data.Results {
		fmt.Println(area.Name)
	}
	return nil
}

func commandMap(cfg *config, args ...string) error {
	return displayLocationAreas(cfg, cfg.nextLocationURL)
}
