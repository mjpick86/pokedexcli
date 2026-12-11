package main

import "fmt"

func commandHelp(cfg *config, params ...string) error {
	fmt.Print("Welcome to the Pokedex!\nUsage:\n\n")
	commandMap := cfg.commandRegistry
	for _, command := range commandMap {
		fmt.Printf("%v: %v\n", command.name, command.description)
	}
	return nil
}