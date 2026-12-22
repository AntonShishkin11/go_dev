package main

import (
	"fmt"
	"log"
	"net/http"
)

func pingHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "pong")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", pingHandler)

	log.Println("Gateway service started on port 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
