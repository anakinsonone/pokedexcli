package commands

import "fmt"

func commandMapb(cfg *Config, args ...string) error {
	if cfg.PrevLocationURL == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	return displayLocationAreas(cfg, cfg.PrevLocationURL)
}
