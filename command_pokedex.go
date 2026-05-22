package main

import "fmt"

func commandPokedex(cfg *config, arg string) error {
	for name := range cfg.CaughtPokemon {
		fmt.Printf(" - %s\n", name)
	}
	return nil
}