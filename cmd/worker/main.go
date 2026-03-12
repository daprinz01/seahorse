package main

import (
	"log"

	_ "github.com/lib/pq"
	"persianblack.com/seahorse/config"
	"persianblack.com/seahorse/internal/worker"
)

func main() {
	// Configuration
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

	// Run
	worker.Run(cfg)
}
