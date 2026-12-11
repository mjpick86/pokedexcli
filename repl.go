package main

import (
	"strings"
	"fmt"
	"bufio"
	"os"
	"github.com/mjpick86/pokedexcli/pokecache"

)

type cliCommand struct {
	name string
	description string
	callback func(*config, ...string) error
}

type config struct {
	commandRegistry map[string]cliCommand
	nextLocationURL string
	prevLocationURL string
	cache pokecache.Cache
	pokedex map[string]Pokemon
}

func cleanInput(text string) []string {
	lowerText := strings.ToLower(text)
	return strings.Fields(lowerText)
}

func startRepl(cfg *config, params ...string) {
	commandMap := cfg.commandRegistry

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanText := cleanInput(input)
		if len(cleanText) == 0 {
			fmt.Println("No command provided")
			continue
		}
		command, ok := commandMap[cleanText[0]]
		params := cleanText[1:]
		if ok {
			if err := command.callback(cfg, params...); err != nil {
				fmt.Println(err.Error())
			} 
		} else {
			fmt.Println("Unknown command")
		}
	}
}