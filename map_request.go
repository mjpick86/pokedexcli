package main

import (
	"fmt"
	"net/http"
	"encoding/json"
	"io"
)

	
func mapRequest(cfg *config, url string) error {
	if url == "" {
		fmt.Println("No more pages remaining.")
		return nil
	}

	if val, ok := cfg.cache.Get(url); ok {
		var locs locationsData
		err := json.Unmarshal(val, &locs)
		if err != nil {
			return err
		}

		cfg.nextLocationURL = locs.Next
		cfg.prevLocationURL = locs.Previous
		for _, result := range locs.Results {
			fmt.Println(result.Name)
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

	var locs locationsData
	if err := json.Unmarshal(dat, &locs); err != nil {
		return err
	}
	cfg.cache.Add(url, dat)

	cfg.nextLocationURL = locs.Next
	cfg.prevLocationURL = locs.Previous
	for _, result := range locs.Results {
		fmt.Println(result.Name)
	}

	return nil
}