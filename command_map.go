package main

type locationsData struct{
	Count int
	Next string
	Previous string
	Results []struct {
		Name string
		Url string
	}
}

func commandMap(cfg *config, params ...string) error {
	err := mapRequest(cfg, cfg.nextLocationURL)
	if err != nil {
		return err
	}
	return nil
}