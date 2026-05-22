package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, locationName string) error {
	if locationName == "" {
		return errors.New("you must provide a location name")
	}

	fmt.Printf("Exploring %s...\n", locationName)

	locationArea, err := cfg.pokeapiClient.GetLocationArea(locationName)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, enc := range locationArea.PokemonEncounters {
		fmt.Printf(" - %s\n", enc.Pokemon.Name)
	}

	return nil
}