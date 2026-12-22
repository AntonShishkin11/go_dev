package ledger

import (
	"math"
	"testing"
)

func TestTransactionValidate(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		tx      Transaction
		wantErr bool
	}{
		{"valid", Transaction{Amount: 100, Category: "Food", Date: "2026-12-22"}, false},
		{"zero_amount", Transaction{Amount: 0, Category: "Food"}, true},
		{"negative_amount", Transaction{Amount: -100, Category: "Food"}, true},
		{"empty_category", Transaction{Amount: 100}, true},
		{"blank_category", Transaction{Amount: 100, Category: " "}, true},
		{"nan_amount", Transaction{Amount: math.NaN(), Category: "Food"}, true},
		{"infinite_amount", Transaction{Amount: math.Inf(1), Category: "Food"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.tx.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("want error: %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestBudgetValidate(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		budget  Budget
		wantErr bool
	}{
		{"valid", Budget{Category: "Food", Limit: 5000}, false},
		{"zero_limit", Budget{Category: "Food", Limit: 0}, true},
		{"negative_limit", Budget{Category: "Food", Limit: -1}, true},
		{"empty_category", Budget{Limit: 5000}, true},
		{"blank_category", Budget{Category: " ", Limit: 5000}, true},
		{"nan_limit", Budget{Category: "Food", Limit: math.NaN()}, true},
		{"infinite_limit", Budget{Category: "Food", Limit: math.Inf(1)}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.budget.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("want error: %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestCheckValid(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		value   Validatable
		wantErr bool
	}{
		{"valid_transaction", Transaction{Amount: 100, Category: "Food"}, false},
		{"invalid_transaction", Transaction{Amount: 0, Category: "Food"}, true},
		{"valid_budget", Budget{Category: "Food", Limit: 5000}, false},
		{"invalid_budget", Budget{Category: "Food", Limit: 0}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := CheckValid(tc.value); (err != nil) != tc.wantErr {
				t.Fatalf("want error: %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestInvalidDataNotStored(t *testing.T) {
	store := newTestStore(t)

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
