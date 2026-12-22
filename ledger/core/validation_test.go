package ledger

import (
	"math"
	"testing"
)

func TestCheckValid(t *testing.T) {
	cases := []struct {
		name  string
		value Validatable
		valid bool
	}{
		{"valid transaction", Transaction{Amount: 100, Category: "Food"}, true},
		{"zero amount", Transaction{Amount: 0, Category: "Food"}, false},
		{"negative amount", Transaction{Amount: -1, Category: "Food"}, false},
		{"non-finite amount", Transaction{Amount: math.NaN(), Category: "Food"}, false},
		{"empty transaction category", Transaction{Amount: 100, Category: ""}, false},
		{"valid budget", Budget{Category: "Food", Limit: 5000}, true},
		{"zero limit", Budget{Category: "Food", Limit: 0}, false},
		{"negative limit", Budget{Category: "Food", Limit: -1}, false},
		{"non-finite limit", Budget{Category: "Food", Limit: math.Inf(1)}, false},
		{"empty budget category", Budget{Category: " ", Limit: 100}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckValid(tc.value)
			if (err == nil) != tc.valid {
				t.Fatalf("unexpected validation result: %v", err)
			}
		})
	}
}

func TestInvalidDataNotStored(t *testing.T) {
	store := NewStore()

	if _, err := store.AddTransaction(Transaction{Amount: -100, Category: "Food"}); err == nil {
		t.Fatal("expected an error for a negative amount")
	}
	if _, err := store.AddTransaction(Transaction{Amount: 100}); err == nil {
		t.Fatal("expected an error for an empty transaction category")
	}
	if len(store.ListTransactions()) != 0 {
		t.Fatal("invalid transactions must not be stored")
	}

	if err := store.SetBudget(Budget{Category: "Food", Limit: 5000}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetBudget(Budget{Category: "Food", Limit: 0}); err == nil {
		t.Fatal("expected an error for a zero budget limit")
	}
	if err := store.SetBudget(Budget{Limit: 100}); err == nil {
		t.Fatal("expected an error for an empty budget category")
	}
	if len(store.budgets) != 1 || store.budgets["Food"].Limit != 5000 {
		t.Fatal("invalid budgets must not be stored")
	}
}
