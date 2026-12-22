package main

import "testing"

func TestTransactions(t *testing.T) {
	transactions = []Transaction{}

	if err := AddTransaction(Transaction{Amount: 0}); err == nil {
		t.Fatal("expected an error for zero amount")
	}

	if err := AddTransaction(Transaction{Amount: 100, Category: "Food"}); err != nil {
		t.Fatal(err)
	}
	if err := AddTransaction(Transaction{Amount: 200, Category: "Transport"}); err != nil {
		t.Fatal(err)
	}

	list := ListTransactions()
	if len(list) != 2 {
		t.Fatalf("expected 2 transactions, got %d", len(list))
	}
	if list[0].ID != 1 || list[1].ID != 2 {
		t.Error("transaction IDs must be 1 and 2")
	}
	if list[0].Amount != 100 || list[1].Amount != 200 {
		t.Error("incorrect transaction amounts")
	}

	list[0].Amount = 0
	if ListTransactions()[0].Amount != 100 {
		t.Error("changing the returned list must not affect storage")
	}
}
