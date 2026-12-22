package main

import (
	"context"
	"log"
	"net/http"

	"github.com/AntonShishkin11/go_dev/gateway/internal/api"
	"github.com/AntonShishkin11/go_dev/ledger/app"
)

func main() {
	svc, closeFn, err := app.New(context.Background())
	if err != nil {
		log.Fatal("Gateway startup failed: ", err)
	}
	defer closeFn()

	handler := api.NewHandler(svc)
	log.Println("Gateway service started on port 8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Println("Gateway stopped:", err)
	}
}
