package main

import (
	"fmt"
)

func commandInspect(cfg *config, pokemon string) error {
	if val, ok := cfg.pokedex[pokemon]; ok {
		var attack int
		var defense int
		var sdefense int
		var sattack int
		var speed int
		var hp int
		for _, stats := range val.Stats {
			switch stats.Stat.Name {
			case "hp":
				hp = stats.BaseStat
			case "attack":
				attack = stats.BaseStat
			case "defense":
				defense = stats.BaseStat
			case "special-attack":
				sattack = stats.BaseStat
			case "special-defense":
				sdefense = stats.BaseStat
			case "speed":
				speed = stats.BaseStat
			}

		}

		fmt.Printf("Name: %s\n", val.Name)
		fmt.Printf("Height: %d\n", val.Height)
		fmt.Printf("Weight: %d\n", val.Weight)
		fmt.Printf("Stats: \n")
		fmt.Printf(" -hp: %d\n", hp)
		fmt.Printf(" -attack: %d\n", attack)
		fmt.Printf(" -defense: %d\n", defense)
		fmt.Printf(" -special-attack: %d\n", sattack)
		fmt.Printf(" -special-defense: %d\n", sdefense)
		fmt.Printf(" -speed: %d\n", speed)
		fmt.Printf("Types:\n")
		for _, pt := range val.Types {
			fmt.Printf(" -%s\n", pt.Type.Name)
		}
		return nil
	}

	fmt.Println("you have not caught that pokemon")

	return nil
}
