package main

import (
	"time"
	"github.com/mjpick86/pokedexcli/pokecache"
)

func main() {
	commandRegistry := map[string]cliCommand{
		"exit": {
			name: "exit",
			description: "Exit the Pokedex",
			callback: commandExit,
		},
		"help": {
			name: "help",
			description: "Displays a help message",
			callback: commandHelp,
		},
		"map": {
			name: "map",
			description: "Lists the next 20 locations",
			callback: commandMap,
		},
		"mapb": {
			name: "mapb",
			description: "Lists the previous 20 locations",
			callback: commandMapb,
		},
		"explore": {
			name: "explore",
			description: "Lists all Pokemon available in the area",
			callback: commandExplore,
		},
		"catch": {
			name: "catch",
			description: "Attempts to catch a given Pokemon",
			callback: commandCatch,
		},
		"inspect": {
			name: "inspect",
			description: "Inspects a caught Pokemon",
			callback: commandInspect,
		},
		"pokedex": {
			name: "pokedex",
			description: "Lists all Pokemon in your Pokedex",
			callback: commandPokedex,
		},
	}
	cfg := config {
		commandRegistry: commandRegistry,
		nextLocationURL: "https://pokeapi.co/api/v2/location-area/?limit=20",
		prevLocationURL: "",
		cache: pokecache.NewCache(5*time.Minute),
		pokedex: make(map[string]Pokemon),
	}
	startRepl(&cfg)
}