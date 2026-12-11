package main

import (
	"fmt"
)

func commandPokedex(cfg *config, params ...string) error {
	if len(cfg.pokedex) == 0 {
		fmt.Println("You have not caught any Pokemon")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for _, val := range cfg.pokedex {
		fmt.Println("-", val.Name)
	}
	return nil
}