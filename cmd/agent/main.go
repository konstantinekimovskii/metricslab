package main

import (
	"github.com/konstantinekimovskii/metricslab/internal/agent"
	"github.com/konstantinekimovskii/metricslab/internal/config"
)

func main() {
	run()
}

func run() {
	cfg := config.NewAgent()
	collector := agent.NewCollector()
	sender := agent.NewSender(cfg.ServerURL, nil)
	runner := agent.NewRunner(cfg, collector, sender)

	runner.Run()
}
