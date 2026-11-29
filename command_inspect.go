package main

import "fmt"

func commandInspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("need pokemon name")
	}

	pokemonName := args[0]
	gotPokemon, ok := cfg.pokedex[pokemonName]
	if !ok {
		return fmt.Errorf("you have not caught that pokemon")
	}

	fmt.Println("Name: ", gotPokemon.Name)
	fmt.Println("Height: ", gotPokemon.Height)
	fmt.Println("Weight: ", gotPokemon.Weight)
	fmt.Println("Stats:")
	for _, pStat := range gotPokemon.Stats {
		fmt.Printf("  -%s: %v\n", pStat.Stat.Name, pStat.BaseStat)
	}
	fmt.Println("Types:")
	for _, pType := range gotPokemon.Types {
		fmt.Printf("  - %s\n", pType.Type.Name)
	}

	return nil
}
