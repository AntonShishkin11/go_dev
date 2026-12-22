package main

import (
	"log"
	"net/http"

	"github.com/AntonShishkin11/go_dev/gateway/internal/api"
	ledger "github.com/AntonShishkin11/go_dev/ledger/core"
)

func main() {
	handler := api.NewHandler(ledger.NewStore())

	log.Println("Gateway service started on port 8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
