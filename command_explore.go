package main

import (
	"fmt"
	"net/http"
	"encoding/json"
	"io"
)

type areaEncounterData struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	GameIndex            int    `json:"game_index"`
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	Location struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Names []struct {
		Name     string `json:"name"`
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
			MaxChance        int `json:"max_chance"`
			EncounterDetails []struct {
				MinLevel int `json:"min_level"`
				MaxLevel int `json:"max_level"`
				Chance   int `json:"chance"`
				Method   struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				ConditionValues []any `json:"condition_values"`
				PokemonDetails  any   `json:"pokemon_details"`
			} `json:"encounter_details"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

func commandExplore(cfg *config, params ...string) error {
	if len(params) == 0 {
		return fmt.Errorf("no location provided")
	}

	fmt.Printf("Exploring %s...\n", params[0])
	url := "https://pokeapi.co/api/v2/location-area/" + params[0]

	if val, ok := cfg.cache.Get(url); ok {
		var encounters areaEncounterData
		err := json.Unmarshal(val, &encounters)
		if err != nil {
			return err
		}

		for _, encounter := range encounters.PokemonEncounters {
			fmt.Println("- " + encounter.Pokemon.Name)
			}

		return nil
	}

	res, err := http.Get(url)
	if err != nil {
		return err
	}

	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("unexpected status: %s", res.Status)
	}

	dat, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}	

	var encounters areaEncounterData
	if err := json.Unmarshal(dat, &encounters); err != nil {
		return err
	}

	cfg.cache.Add(url, dat)

	fmt.Println("Found Pokemon:")
	for _, encounter := range encounters.PokemonEncounters {
		fmt.Println("- " + encounter.Pokemon.Name)
	}

	return nil

}
