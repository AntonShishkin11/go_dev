package main

import (
	"log"

	ledger "github.com/AntonShishkin11/go_dev/ledger/core"
)

func main() {
	store, err := ledger.OpenPostgresStore()
	if err != nil {
		log.Fatal("Ledger startup failed: ", err)
	}
	defer store.Close()

	budgets, err := store.ListBudgets()
	if err != nil {
		log.Fatal("Cannot read budgets (apply Goose migrations): ", err)
	}
	transactions, err := store.ListTransactions()
	if err != nil {
		log.Fatal("Cannot read transactions: ", err)
	}

	log.Println("Ledger service started")
	log.Printf("Budgets in PostgreSQL: %d", len(budgets))
	log.Printf("Transactions in PostgreSQL: %d", len(transactions))
}
