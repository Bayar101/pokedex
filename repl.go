package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/bayar101/pokedexcli/internal/pokeapi"
)

type config struct {
	pokeapiClient pokeapi.Client
	NextLocationURL *string
	PrevLocationURL *string
	CaughtPokemon map[string]pokeapi.Pokemon
}

func startRepl(cfg *config){
	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := CleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}
		commandName := words[0]
		args := ""
		if len(words) > 1 {
			args = words[1]
		}
		command, exists := getCommands()[commandName]
		if exists {
			err := command.callback(cfg, args)
			if err != nil {
				fmt.Println(err)
			}
			continue
		}else {
			fmt.Println("Unknown command")
			continue
		}
	}
}

func CleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

type cliCommand struct {
	name string
	description string
	callback func(cfg *config, arg string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name: "help",
			description: "Displays a help message",
			callback: commandHelp,
		},
		"exit": {
			name: "exit",
			description: "Exit the Pokedex",
			callback: commandExit,
		},
		"explore": {
			name: "explore",
			description: "Displays a list of pokemon in a location",
			callback: commandExplore,
		},
		"catch": {
			name: "catch",
			description: "Throws a Pokeball at a pokemon",
			callback: commandCatch,
		},
		"inspect": {
			name: "inspect",
			description: "Inspects a pokemon",
			callback: commandInspect,
		},
		"pokedex": {
			name: "pokedex",
			description: "Displays a list of caught pokemon",
			callback: commandPokedex,
		},
		"map": {
			name: "map",
			description: "Displays a list of maps",
			callback: commandMapf,
		},
		"mapb": {
			name: "mapb",
			description: "Displays a list of maps backwards",
			callback: commandMapb,
		},
	}
}
