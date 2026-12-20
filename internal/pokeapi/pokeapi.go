package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const baseLocationAreaURL = "https://pokeapi.co/api/v2/location-area/"

type LocationAreaResponse struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

// GetLocationAreas fetches a page of location areas. An empty url fetches
// the first page from the base location-area endpoint.
func GetLocationAreas(url string) (LocationAreaResponse, error) {
	if url == "" {
		url = baseLocationAreaURL
	}

	res, err := http.Get(url)
	if err != nil {
		return LocationAreaResponse{}, err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return LocationAreaResponse{}, fmt.Errorf("request to %s failed with status %d", url, res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	var data LocationAreaResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return LocationAreaResponse{}, err
	}
	return data, nil
}
