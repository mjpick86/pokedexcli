package main

import (
	"fmt"
)

func commandInspect(cfg *config, params ...string) error {
	if len(params) == 0 {
		return fmt.Errorf("No Pokemon provided")
	}

	poke, ok := cfg.pokedex[params[0]]
	if !ok {
		return fmt.Errorf("You have not caught a %s\n", params[0])
	}

	fmt.Println("Name:", poke.Name)
	fmt.Println("Height:", poke.Height)
	fmt.Println("Weight:", poke.Weight)
	fmt.Println("Stats:")
	for _, stat := range poke.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, pokeType := range poke.Types {
		fmt.Println("  -", pokeType.Type.Name)
	}
	return nil

}