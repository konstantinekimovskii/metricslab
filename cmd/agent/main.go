package main

import (
	"log"
	"os"

	"github.com/konstantinekimovskii/metricslab/internal/agent"
	"github.com/konstantinekimovskii/metricslab/internal/config"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.ParseAgent(os.Args[1:])
	if err != nil {
		return err
	}

	collector := agent.NewCollector()
	sender := agent.NewSender(cfg.ServerURL, nil)
	runner := agent.NewRunner(cfg, collector, sender)

	runner.Run()
	return nil
}
