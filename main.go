package main

import (
	"time"

	"github.com/shonen787/pokedex/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, time.Minute*5)
	cfg := &config{
		pokeapiClient: pokeClient,
    pokedex: make(map[string]pokeapi.PokemonStr, 0),   
  }

	startRepl(cfg)
}

