package main

import (
	"log"
	"net/http"
	"os"

	"github.com/konstantinekimovskii/metricslab/internal/config"
	"github.com/konstantinekimovskii/metricslab/internal/handler"
	"github.com/konstantinekimovskii/metricslab/internal/repository"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.ParseServer(os.Args[1:])
	if err != nil {
		return err
	}

	storage := repository.NewMemStorage()
	metrics := handler.NewMetrics(storage)

	return http.ListenAndServe(cfg.Addr, metrics.Router())
}
