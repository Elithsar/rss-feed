package main

import (
	"fmt"

	"github.com/elithsar/rss-feed/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Errorf("could not read config: %v", err)
		return
	}

	cfg.SetUser("Lane")

	cfg, err = config.Read()
	if err != nil {
		fmt.Errorf("could not read config: %v", err)
		return
	}

	fmt.Printf("%s", cfg)
}
