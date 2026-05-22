package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, arg string) error {
	if arg == "" {
		return errors.New("you must provide a pokemon name")
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", arg)

	catchChange := rand.Intn(100)

	pokemon, err := cfg.pokeapiClient.GetPokemon(arg)
	if err != nil {
		return err
	}
	
	if catchChange < pokemon.BaseExperience {
		fmt.Printf("%s escaped!\n", arg)
	}else {
		fmt.Printf("%s was caught!\n", arg)
		cfg.CaughtPokemon[arg] = pokemon
	}

	return nil
}