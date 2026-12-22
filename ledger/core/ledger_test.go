package ledger

import (
	"errors"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	store := NewStore()
	t.Cleanup(store.Reset)
	return store
}

func TestTransactions(t *testing.T) {
	store := newTestStore(t)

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
	t.Run("within_limit_and_exceeded", func(t *testing.T) {
		store := newTestStore(t)
		if err := store.SetBudget(Budget{Category: "Food", Limit: 5000}); err != nil {
			t.Fatal(err)
		}
		if _, err := store.AddTransaction(Transaction{Amount: 3000, Category: "Food"}); err != nil {
			t.Fatal(err)
		}

		before := len(store.ListTransactions())
		if _, err := store.AddTransaction(Transaction{Amount: 2500, Category: "Food"}); !errors.Is(err, ErrBudgetExceeded) {
			t.Fatalf("expected budget exceeded, got %v", err)
		}
		if after := len(store.ListTransactions()); after != before || after != 1 {
			t.Fatalf("rejected transaction changed the list: before=%d, after=%d", before, after)
		}
	})

	t.Run("exact_limit", func(t *testing.T) {
		store := newTestStore(t)
		if err := store.SetBudget(Budget{Category: "Food", Limit: 5000}); err != nil {
			t.Fatal(err)
		}
		if _, err := store.AddTransaction(Transaction{Amount: 3000, Category: "Food"}); err != nil {
			t.Fatal(err)
		}
		if _, err := store.AddTransaction(Transaction{Amount: 2000, Category: "Food"}); err != nil {
			t.Fatalf("exact limit must be accepted: %v", err)
		}
		if _, err := store.AddTransaction(Transaction{Amount: 1, Category: "Food"}); !errors.Is(err, ErrBudgetExceeded) {
			t.Fatalf("expected budget exceeded, got %v", err)
		}
		if len(store.ListTransactions()) != 2 {
			t.Fatal("expected two saved transactions")
		}
	})

	t.Run("category_without_budget", func(t *testing.T) {
		store := newTestStore(t)
		if err := store.SetBudget(Budget{Category: "Food", Limit: 5000}); err != nil {
			t.Fatal(err)
		}
		if _, err := store.AddTransaction(Transaction{Amount: 6000, Category: "Transport"}); err != nil {
			t.Fatal(err)
		}
		if len(store.ListTransactions()) != 1 {
			t.Fatal("expected one saved transaction")
		}
	})

	t.Run("update_budget", func(t *testing.T) {
		store := newTestStore(t)
		if err := store.SetBudget(Budget{Category: "Food", Limit: 1000}); err != nil {
			t.Fatal(err)
		}
		if _, err := store.AddTransaction(Transaction{Amount: 1000, Category: "Food"}); err != nil {
			t.Fatal(err)
		}
		if _, err := store.AddTransaction(Transaction{Amount: 500, Category: "Food"}); !errors.Is(err, ErrBudgetExceeded) {
			t.Fatalf("expected budget exceeded, got %v", err)
		}
		if err := store.SetBudget(Budget{Category: "Food", Limit: 1500}); err != nil {
			t.Fatal(err)
		}
		tx, err := store.AddTransaction(Transaction{Amount: 500, Category: "Food"})
		if err != nil || tx.ID != 2 {
			t.Fatalf("expected transaction ID 2, got %+v, %v", tx, err)
		}
	})
}

func TestListBudgets(t *testing.T) {
	store := newTestStore(t)
	if err := store.SetBudget(Budget{Category: "Transport", Limit: 2000}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetBudget(Budget{Category: "Food", Limit: 5000}); err != nil {
		t.Fatal(err)
	}
	list := store.ListBudgets()
	if len(list) != 2 || list[0].Category != "Food" || list[1].Category != "Transport" {
		t.Fatalf("unexpected budget list: %+v", list)
	}
	list[0].Limit = 0
	if store.ListBudgets()[0].Limit != 5000 {
		t.Fatal("changing the returned budget must not affect storage")
	}
}

func TestReset(t *testing.T) {
	store := newTestStore(t)
	if err := store.SetBudget(Budget{Category: "Food", Limit: 5000}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AddTransaction(Transaction{Amount: 100, Category: "Food"}); err != nil {
		t.Fatal(err)
	}

	store.Reset()
	if len(store.ListTransactions()) != 0 || len(store.ListBudgets()) != 0 {
		t.Fatal("Reset must clear all data")
	}
	tx, err := store.AddTransaction(Transaction{Amount: 200, Category: "Food"})
	if err != nil || tx.ID != 1 {
		t.Fatalf("expected ID 1 after Reset, got %+v, %v", tx, err)
	}
}
