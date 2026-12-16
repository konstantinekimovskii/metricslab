package main

import (
	"log"
	"os"

	"github.com/konstantinekimovskii/metricslab/internal/agent"
	"github.com/konstantinekimovskii/metricslab/internal/config"
)

func main() {
	cfg, err := config.ParseAgent(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}

	collector := agent.NewCollector()
	sender := agent.NewSender(cfg.ServerURL, nil)
	runner := agent.NewRunner(cfg, collector, sender)
	runner.Run()
}
