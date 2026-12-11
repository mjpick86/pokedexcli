package main

func commandMapb(cfg *config, params ...string) error {
	err := mapRequest(cfg, cfg.prevLocationURL)
	if err != nil {
		return err
	}
	return nil
}