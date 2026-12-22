package ledger

import (
	"errors"
	"strings"
	"testing"
	"testing/iotest"
)

func TestLoadBudgets(t *testing.T) {
	store := newTestStore(t)

	data := `[{"category":"Food","limit":5000},{"category":"Transport","limit":2000}]`
	if err := store.LoadBudgets(strings.NewReader(data)); err != nil {
		t.Fatal(err)
	}

	if len(store.budgets) != 2 || store.budgets["Food"].Limit != 5000 || store.budgets["Transport"].Limit != 2000 {
		t.Fatal("budgets were not loaded correctly")
	}

	update := `[{"category":"Food","limit":6000}]`
	if err := store.LoadBudgets(strings.NewReader(update)); err != nil {
		t.Fatal(err)
	}
	if store.budgets["Food"].Limit != 6000 {
		t.Error("existing budget was not updated")
	}
}

func TestLoadBudgetsInvalidJSON(t *testing.T) {
	store := newTestStore(t)
	if err := store.SetBudget(Budget{Category: "Food", Limit: 5000}); err != nil {
		t.Fatal(err)
	}

	if err := store.LoadBudgets(strings.NewReader(`[{"category": "Food", "limit": }`)); err == nil {
		t.Fatal("expected an error for invalid JSON")
	}
	if store.budgets["Food"].Limit != 5000 || len(store.budgets) != 1 {
		t.Fatal("invalid JSON must not change existing budgets")
	}
	if err := store.LoadBudgets(strings.NewReader("null")); err == nil {
		t.Fatal("expected an error for JSON null")
	}
}

func TestLoadBudgetsReadError(t *testing.T) {
	store := newTestStore(t)
	readErr := errors.New("read error")
	if err := store.LoadBudgets(iotest.ErrReader(readErr)); !errors.Is(err, readErr) {
		t.Fatalf("expected wrapped read error, got %v", err)
	}
}

func TestLoadBudgetsInvalidData(t *testing.T) {
	store := newTestStore(t)
	if err := store.SetBudget(Budget{Category: "Food", Limit: 5000}); err != nil {
		t.Fatal(err)
	}

	data := `[{"category":"Food","limit":6000},{"category":"Transport","limit":0}]`
	if err := store.LoadBudgets(strings.NewReader(data)); err == nil {
		t.Fatal("expected an error for an invalid budget")
	}
	if len(store.budgets) != 1 || store.budgets["Food"].Limit != 5000 {
		t.Fatal("invalid budget list must not change storage")
	}
}
