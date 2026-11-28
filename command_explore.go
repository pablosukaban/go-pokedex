package main

import "fmt"

func commandExplore(cfg *config, args ...string) error {

	if len(args) == 0 {
		return fmt.Errorf("no args for request")
	}

	locationName := args[0]
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", locationName)

	fmt.Printf("Exploring %s...\n", locationName)

	data, err := cfg.pokeAPI.GetPokemonsByLocation(url)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")

	for _, encounter := range data.Pokemon_encounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}
