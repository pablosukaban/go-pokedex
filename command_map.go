package main

import (
	"fmt"
)

func commandMap(cfg *config, args ...string) error {
	locationAreaURL := "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20"
	if cfg.mapURLNext != "" {
		locationAreaURL = cfg.mapURLNext
	}

	locAreaResp, err := cfg.pokeAPI.GetLocAreas(locationAreaURL)
	if err != nil {
		return err
	}

	if len(locAreaResp.Results) == 0 || locAreaResp.Count == 0 {
		return fmt.Errorf("locations not found")
	}

	for _, area := range locAreaResp.Results {
		fmt.Println(area.Name)
	}

	cfg.mapURLNext = locAreaResp.Next
	cfg.mapURLPrev = locAreaResp.Previous

	return nil
}
