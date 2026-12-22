package main

import (
	"context"
	"log"

	"github.com/AntonShishkin11/go_dev/ledger/app"
)

func main() {
	ctx := context.Background()
	svc, closeFn, err := app.New(ctx)
	if err != nil {
		log.Fatal("Ledger startup failed: ", err)
	}
	defer closeFn()

	budgets, err := svc.ListBudgets(ctx)
	if err != nil {
		log.Fatal("Cannot read budgets (apply Goose migrations): ", err)
	}
	transactions, err := svc.ListTransactions(ctx)
	if err != nil {
		log.Fatal("Cannot read transactions: ", err)
	}

	log.Println("Ledger service started")
	log.Printf("Budgets in PostgreSQL: %d", len(budgets))
	log.Printf("Transactions in PostgreSQL: %d", len(transactions))
}
