package main

import (
	"time"

	"github.com/bayar101/pokedexcli/internal/pokeapi"
)


func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, time.Minute*5)
	cfg := &config{
		pokeapiClient: pokeClient,
		CaughtPokemon: make(map[string]pokeapi.Pokemon),
	}
	startRepl(cfg)
}
