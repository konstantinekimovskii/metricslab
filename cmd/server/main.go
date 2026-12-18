package main

import (
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/konstantinekimovskii/metricslab/internal/config"
	"github.com/konstantinekimovskii/metricslab/internal/handler"
	"github.com/konstantinekimovskii/metricslab/internal/repository"
)

const defaultReadHeaderTimeout = 5 * time.Second

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.ParseServer(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	storage := repository.NewMemStorage()
	metrics := handler.NewMetrics(storage)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           metrics.Router(),
		ReadHeaderTimeout: defaultReadHeaderTimeout,
	}

	return srv.ListenAndServe()
}
