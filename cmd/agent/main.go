package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"os"

	"github.com/konstantinekimovskii/metricslab/internal/agent"
	"github.com/konstantinekimovskii/metricslab/internal/config"
)

func main() {
	cfg, err := config.ParseAgent(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		log.Fatal(err)
	}

	collector := agent.NewCollector()
	sender := agent.NewSender(cfg.ServerURL, nil)
	runner := agent.NewRunner(cfg.PollInterval, cfg.ReportInterval, collector, sender)
	runner.Run(context.Background())
}
