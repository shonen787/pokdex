package main

import (
	"fmt"
	"math/rand"
)

var count int

func commandCatch(cfg *config, pokemon string) error {
	if len(pokemon) == 0 {
		return nil
	}

	resp, err := cfg.pokeapiClient.CapturePokemon(pokemon)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", resp.Name)
	chance := rand.Intn(resp.BaseExperience)
	if chance > resp.BaseExperience*2/3 {

		cfg.pokedex[pokemon] = resp
		fmt.Println(resp.Name, " was caught!")
	} else {
		fmt.Println(resp.Name, " escaped!")
	}
	return nil
}
