package main

import (
	"time"

	"github.com/pablosukaban/go-pokedex/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	cfg := config{
		pokeAPI:  pokeClient,
		commands: getCommands(),
		pokedex:  map[string]pokeapi.PokemonByNameResponse{},
	}

	startRepl(&cfg)
}
