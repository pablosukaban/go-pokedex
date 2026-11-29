package main

import (
	"fmt"
	"math/rand/v2"
)

// catchThreshold: чем больше, тем легче ловить. Подкручивай на глаз.
const catchThreshold = 60

// tryCatch бросает число от 0 до baseExp: чем больше опыт, тем реже оно меньше порога.
func tryCatch(baseExp int) bool {
	if baseExp <= 0 {
		return true // rand.IntN паникует на 0, а покемон без опыта ловится всегда
	}
	return rand.IntN(baseExp) < catchThreshold
}

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("need pokemon name")
	}

	pokemonName := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", pokemonName)

	pokemon, err := cfg.pokeAPI.GetPokemonByName(url)
	if err != nil {
		return err
	}

	if !tryCatch(pokemon.BaseExperience) {
		fmt.Printf("%s escaped!\n", pokemonName)
		return nil
	}

	cfg.pokedex[pokemonName] = pokemon

	fmt.Printf("%s was caught!\n", pokemonName)
	fmt.Println("You may now inspect it with the inspect command.")

	return nil
}
