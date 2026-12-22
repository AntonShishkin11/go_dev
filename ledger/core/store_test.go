package ledger

import "testing"

func TestTransactions(t *testing.T) {
	store := NewStore()

	if _, err := store.AddTransaction(Transaction{Amount: 0}); err == nil {
		t.Fatal("expected an error for zero amount")
	}

	if _, err := store.AddTransaction(Transaction{Amount: 100, Category: "Food"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AddTransaction(Transaction{Amount: 200, Category: "Transport"}); err != nil {
		t.Fatal(err)
	}

	list := store.ListTransactions()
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
	if store.ListTransactions()[0].Amount != 100 {
		t.Error("changing the returned list must not affect storage")
	}
}

func TestBudgetLimit(t *testing.T) {
	store := NewStore()

	if err := store.SetBudget(Budget{Category: "Food", Limit: 5000}); err != nil {
		t.Fatal(err)
	}

	if _, err := store.AddTransaction(Transaction{Amount: 3000, Category: "Food"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AddTransaction(Transaction{Amount: 2000, Category: "Food"}); err != nil {
		t.Fatalf("transaction at the exact limit must be accepted: %v", err)
	}
	if _, err := store.AddTransaction(Transaction{Amount: 1, Category: "Food"}); err == nil || err.Error() != "budget exceeded" {
		t.Fatalf("expected budget exceeded, got %v", err)
	}
	if len(store.ListTransactions()) != 2 {
		t.Fatal("rejected transaction must not be stored")
	}

	if _, err := store.AddTransaction(Transaction{Amount: 6000, Category: "Transport"}); err != nil {
		t.Fatalf("category without a budget must be accepted: %v", err)
	}

	if err := store.SetBudget(Budget{Category: "Food", Limit: 6000}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AddTransaction(Transaction{Amount: 1000, Category: "Food"}); err != nil {
		t.Fatalf("transaction must be accepted after increasing the budget: %v", err)
	}

	list := store.ListTransactions()
	if len(list) != 4 || list[3].ID != 4 {
		t.Fatal("incorrect transaction list after budget update")
	}
}

func TestCreatedTransaction(t *testing.T) {
	store := NewStore()
	tx, err := store.AddTransaction(Transaction{Amount: 100, Category: "Food"})
	if err != nil || tx.ID != 1 {
		t.Fatalf("expected a created transaction with ID 1, got %+v, %v", tx, err)
	}
}
