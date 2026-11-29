package main

import "fmt"

func commandPokedex(cfg *config, args ...string) error {
	if len(cfg.pokedex) == 0 {
		return fmt.Errorf("no pokemons yet")
	}
	fmt.Println("Your Pokedex:")
	for _, v := range cfg.pokedex {
		fmt.Printf(" - %s \n", v.Name)
	}
	return nil
}
