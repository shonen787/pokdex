package main

import (
	"fmt"
)

func commandExplore(cfg *config, location string) error {
	fmt.Printf("Exploring %s...\n", location)
  pokenco, err := cfg.pokeapiClient.ListPokemon(location)
	if err != nil {
		return err
	}
  fmt.Println("Found Pokemon:")
	for _, pokemon := range pokenco.Encounters {
		fmt.Printf(" - %v\n", pokemon.Pokemon.Name)
	}

	return nil
}
