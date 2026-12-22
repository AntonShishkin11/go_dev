package main

import (
	"log"
	"net/http"

	"github.com/AntonShishkin11/go_dev/gateway/internal/api"
	ledger "github.com/AntonShishkin11/go_dev/ledger/core"
)

func main() {
	store, err := ledger.OpenPostgresStore()
	if err != nil {
		log.Fatal("Gateway startup failed: ", err)
	}
	defer store.Close()

	handler := api.NewHandler(store)
	log.Println("Gateway service started on port 8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Println("Gateway stopped:", err)
	}
}
