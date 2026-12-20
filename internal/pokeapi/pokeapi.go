package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/anakinsonone/pokedexcli/internal/pokecache"
)

const baseLocationAreaURL = "https://pokeapi.co/api/v2/location-area/"
const basePokemonURL = "https://pokeapi.co/api/v2/pokemon/"

var cache = pokecache.NewCache(5 * time.Minute)

type Pokemon struct {
	Name           string        `json:"name"`
	BaseExperience int           `json:"base_experience"`
	Height         int           `json:"height"`
	Weight         int           `json:"weight"`
	Stats          []PokemonStat `json:"stats"`
	Types          []PokemonType `json:"types"`
}

type PokemonStat struct {
	BaseStat int `json:"base_stat"`
	Stat     struct {
		Name string `json:"name"`
	} `json:"stat"`
}

type PokemonType struct {
	Slot int `json:"slot"`
	Type struct {
		Name string `json:"name"`
	} `json:"type"`
}

type LocationAreaResponse struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type LocationAreaDetails struct {
	Name              string             `json:"name"`
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonEncounter struct {
	Pokemon struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"pokemon"`
}

// getJSON returns the JSON body for url, using the cache when possible.
// Bytes are only cached after the network request and decoding succeed.
func getJSON(url string, out any) error {
	body, ok := cache.Get(url)
	fromCache := ok

	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		if res.StatusCode < 200 || res.StatusCode > 299 {
			return fmt.Errorf("request to %s failed with status %d", url, res.StatusCode)
		}

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}
	}

	if err := json.Unmarshal(body, out); err != nil {
		return err
	}

	if !fromCache {
		cache.Add(url, body)
	}
	return nil
}

// GetLocationAreas fetches a page of location areas. An empty url fetches
// the first page from the base location-area endpoint.
func GetLocationAreas(url string) (LocationAreaResponse, error) {
	if url == "" {
		url = baseLocationAreaURL
	}

	var data LocationAreaResponse
	if err := getJSON(url, &data); err != nil {
		return LocationAreaResponse{}, err
	}
	return data, nil
}

// GetLocationArea fetches details (including Pokemon encounters) for a single
// location area by name or id.
func GetLocationArea(name string) (LocationAreaDetails, error) {
	var data LocationAreaDetails
	if err := getJSON(baseLocationAreaURL+name, &data); err != nil {
		return LocationAreaDetails{}, err
	}
	return data, nil
}

// GetPokemon fetches information about a Pokemon by name or id.
func GetPokemon(name string) (Pokemon, error) {
	var data Pokemon
	if err := getJSON(basePokemonURL+name, &data); err != nil {
		return Pokemon{}, err
	}
	return data, nil
}
