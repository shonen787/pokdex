package main

import (
	"fmt"
	"strings"
)

func commandPokedex(cfg *config, pokemon string) error {
	fmt.Println("Your Pokedex:")
	for key := range cfg.pokedex {
		fmt.Printf(" - %s\n", strings.ToLower(key))
	}

	return nil
}
