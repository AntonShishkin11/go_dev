package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)

type Transaction struct {
	ID          int
	Amount      float64
	Category    string
	Description string
	Date        string
}

var transactions = []Transaction{}

func AddTransaction(tx Transaction) error {
	if err := tx.Validate(); err != nil {
		return err
	}

	if budget, exists := budgets[tx.Category]; exists {
		total := tx.Amount
		for _, saved := range transactions {
			if saved.Category == tx.Category {
				total += saved.Amount
			}
		}

		if total > budget.Limit {
			return errors.New("budget exceeded")
		}
	}

	tx.ID = len(transactions) + 1
	transactions = append(transactions, tx)
	return nil
}

func ListTransactions() []Transaction {
	result := make([]Transaction, len(transactions))
	copy(result, transactions)
	return result
}

func main() {
	fmt.Println("Ledger service started")

	file, err := os.Open("budgets.json")
	if err != nil {
		fmt.Println("Error opening budgets:", err)
		return
	}
	defer file.Close()

	if err := LoadBudgets(bufio.NewReader(file)); err != nil {
		fmt.Println("Error loading budgets:", err)
		return
	}

	fmt.Printf("Budgets loaded: %d\n", len(budgets))

	checks := []Validatable{
		Transaction{Amount: 100, Category: "Food"},
		Transaction{Amount: -100, Category: "Food"},
		Budget{Category: "Food", Limit: 5000},
		Budget{Category: "Food", Limit: 0},
	}

	for _, v := range checks {
		if err := CheckValid(v); err != nil {
			fmt.Printf("Validation failed (%T): %v\n", v, err)
		} else {
			fmt.Printf("Validation passed (%T)\n", v)
		}
	}

	examples := []Transaction{
		{Amount: 1200, Category: "Food", Description: "Groceries", Date: "2026-12-20"},
		{Amount: 350, Category: "Transport", Description: "Taxi", Date: "2026-12-21"},
		{Amount: 3800, Category: "Food", Description: "Supermarket", Date: "2026-12-22"},
		{Amount: 500, Category: "Food", Description: "Cafe", Date: "2026-12-22"},
		{Amount: 2500, Category: "Entertainment", Description: "Cinema", Date: "2026-12-22"},
	}

	for _, tx := range examples {
		if err := AddTransaction(tx); err != nil {
			fmt.Printf("Transaction rejected (%s, %.2f): %v\n", tx.Category, tx.Amount, err)
		} else {
			fmt.Printf("Transaction added (%s, %.2f)\n", tx.Category, tx.Amount)
		}
	}

	fmt.Println("Transactions:")
	for _, tx := range ListTransactions() {
		fmt.Printf("ID: %d | Amount: %.2f | Category: %s | Description: %s | Date: %s\n",
			tx.ID, tx.Amount, tx.Category, tx.Description, tx.Date)
	}
}
