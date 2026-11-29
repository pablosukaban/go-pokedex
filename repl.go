package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/pablosukaban/go-pokedex/pokeapi"
)

const (
	MAP_COMMAND     = "map"
	MAPB_COMMAND    = "mapb"
	HELP_COMMAND    = "help"
	EXIT_COMMAND    = "exit"
	EXPLORE_COMMAND = "explore"
	CATCH_COMMAND   = "catch"
	INSPECT_COMMAND = "inspect"
	POKEDEX_COMMAND = "pokedex"
)

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Get the next page of locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Get the previous page of locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore <location_name>",
			description: "Explore a location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon_name>",
			description: "Attempt to catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:     "inspect <pokemon_name>",
			callback: commandInspect,
		},
		"pokedex": {
			name:     "pokedex",
			callback: commandPokedex,
		},
	}
}

type config struct {
	commands   map[string]cliCommand
	pokeAPI    pokeapi.Client
	mapURLNext string
	mapURLPrev string
	pokedex    map[string]pokeapi.PokemonByNameResponse
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func cleanInput(text string) []string {
	lower := strings.ToLower(text)
	res := strings.Fields(lower)

	return res
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		if err := scanner.Err(); err != nil {
			fmt.Printf("error: %v", err)
			continue
		}
		ok := scanner.Scan()
		if !ok {
			fmt.Printf("not ok")
			continue
		}
		cleaned := cleanInput(scanner.Text())
		if len(cleaned) == 0 {
			fmt.Println("no text")
			continue
		}

		commandName := cleaned[0]
		args := []string{}
		if len(cleaned) > 1 {
			args = cleaned[1:]
		}

		command, ok := cfg.commands[commandName]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		if err := command.callback(cfg, args...); err != nil {
			fmt.Println(err)
			continue
		}
	}
}
