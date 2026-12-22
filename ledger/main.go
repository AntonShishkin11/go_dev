package main

import (
	"errors"
	"fmt"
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
	if tx.Amount == 0 {
		return errors.New("transaction amount must not be zero")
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

	examples := []Transaction{
		{Amount: 1200, Category: "Food", Description: "Groceries", Date: "2026-12-20"},
		{Amount: 350, Category: "Transport", Description: "Taxi", Date: "2026-12-21"},
		{Amount: 2500, Category: "Entertainment", Description: "Cinema", Date: "2026-12-22"},
	}

	for _, tx := range examples {
		if err := AddTransaction(tx); err != nil {
			fmt.Println("Error:", err)
		}
	}

	fmt.Println("Transactions:")
	for _, tx := range ListTransactions() {
		fmt.Printf("ID: %d | Amount: %.2f | Category: %s | Description: %s | Date: %s\n",
			tx.ID, tx.Amount, tx.Category, tx.Description, tx.Date)
	}
}
