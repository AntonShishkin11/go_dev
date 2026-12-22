package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/AntonShishkin11/go_dev/gateway/internal/api"
	"github.com/AntonShishkin11/go_dev/ledger/app"
)

func main() {
	timeout := api.DefaultRequestTimeout
	if value := os.Getenv("REQUEST_TIMEOUT"); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil || parsed <= 0 {
			log.Fatal("REQUEST_TIMEOUT must be a positive duration, for example 2s")
		}
		timeout = parsed
	}

	svc, closeFn, err := app.New(context.Background())
	if err != nil {
		log.Fatal("Gateway startup failed: ", err)
	}
	defer closeFn()

	handler := api.NewHandlerWithTimeout(svc, timeout)
	log.Println("Request timeout:", timeout)
	log.Println("Gateway service started on port 8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Println("Gateway stopped:", err)
	}
}
