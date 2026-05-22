package main

import (
	"errors"
	"fmt"
)

func commandMapf(cfg *config, arg string) error {
	locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.NextLocationURL)
	if err != nil {
		return err
	}

	cfg.NextLocationURL = locationsResp.Next
	cfg.PrevLocationURL = locationsResp.Previous

	for _, location := range locationsResp.Results {
		fmt.Println(location.Name)
	}

	return nil
}


func commandMapb(cfg *config, arg string) error {
	if cfg.PrevLocationURL == nil {
		return errors.New("you're on the first page")
	}
	
	locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.PrevLocationURL)
	if err != nil {
		return err
	}

	cfg.NextLocationURL = locationsResp.Next
	cfg.PrevLocationURL = locationsResp.Previous

	for _, location := range locationsResp.Results {
		fmt.Println(location.Name)
	}

	return nil
}

