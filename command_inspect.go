package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, arg string) error {
	if arg == "" {
		return errors.New("you must provide a pokemon name")
	}

	pokemon, ok := cfg.CaughtPokemon[arg]
	if !ok {
		fmt.Printf("you have not caught that pokemon\n")
		return nil
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weight)
	fmt.Print("Stats: \n",)
	for _, stat := range pokemon.Stats {
		fmt.Printf(" - %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Print("Types: \n",)
	for _, t := range pokemon.Types {
		fmt.Printf(" - %s\n", t.Type.Name)
	}

	return nil
}