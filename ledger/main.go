package main

import (
	"bufio"
	"fmt"
	"os"

	ledger "github.com/AntonShishkin11/go_dev/ledger/core"
)

func main() {
	fmt.Println("Ledger service started")
	store := ledger.NewStore()

	file, err := os.Open("budgets.json")
	if err != nil {
		fmt.Println("Error opening budgets:", err)
		return
	}
	defer file.Close()

	if err := store.LoadBudgets(bufio.NewReader(file)); err != nil {
		fmt.Println("Error loading budgets:", err)
		return
	}

	fmt.Printf("Budgets loaded: %d\n", len(store.ListBudgets()))

	checks := []ledger.Validatable{
		ledger.Transaction{Amount: 100, Category: "Food"},
		ledger.Transaction{Amount: -100, Category: "Food"},
		ledger.Budget{Category: "Food", Limit: 5000},
		ledger.Budget{Category: "Food", Limit: 0},
	}

	for _, v := range checks {
		if err := ledger.CheckValid(v); err != nil {
			fmt.Printf("Validation failed (%T): %v\n", v, err)
		} else {
			fmt.Printf("Validation passed (%T)\n", v)
		}
	}

	examples := []ledger.Transaction{
		{Amount: 1200, Category: "Food", Description: "Groceries", Date: "2026-12-20"},
		{Amount: 350, Category: "Transport", Description: "Taxi", Date: "2026-12-21"},
		{Amount: 3800, Category: "Food", Description: "Supermarket", Date: "2026-12-22"},
		{Amount: 500, Category: "Food", Description: "Cafe", Date: "2026-12-22"},
		{Amount: 2500, Category: "Entertainment", Description: "Cinema", Date: "2026-12-22"},
	}

	for _, tx := range examples {
		if _, err := store.AddTransaction(tx); err != nil {
			fmt.Printf("Transaction rejected (%s, %.2f): %v\n", tx.Category, tx.Amount, err)
		} else {
			fmt.Printf("Transaction added (%s, %.2f)\n", tx.Category, tx.Amount)
		}
	}

	fmt.Println("Transactions:")
	for _, tx := range store.ListTransactions() {
		fmt.Printf("ID: %d | Amount: %.2f | Category: %s | Description: %s | Date: %s\n",
			tx.ID, tx.Amount, tx.Category, tx.Description, tx.Date)
	}
}
