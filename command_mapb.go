package main

import "fmt"

func commandMapb(cfg *config) error {
	if cfg.prevLocationURL == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	return displayLocationAreas(cfg, cfg.prevLocationURL)
}
