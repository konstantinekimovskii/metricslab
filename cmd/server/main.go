package main

import (
	"log"
	"net/http"

	"github.com/konstantinekimovskii/metricslab/internal/handler"
	"github.com/konstantinekimovskii/metricslab/internal/repository"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	storage := repository.NewMemStorage()
	metrics := handler.NewMetrics(storage)

	return http.ListenAndServe("localhost:8080", http.HandlerFunc(metrics.Update))
}
