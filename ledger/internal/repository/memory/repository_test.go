package memory

import (
	"context"
	"testing"

	"github.com/AntonShishkin11/go_dev/ledger/domain"
)

func TestReset(t *testing.T) {
	r := New()
	t.Cleanup(r.Reset)
	ctx := context.Background()
	if err := r.UpsertBudget(ctx,domain.Budget{Category:"Food",Limit:5000}); err != nil { t.Fatal(err) }
	if _, err := r.InsertExpense(ctx,domain.Transaction{Category:"Food",Amount:100}); err != nil { t.Fatal(err) }
	r.Reset()
	budgets, _ := r.ListBudgets(ctx)
	expenses, _ := r.ListTransactions(ctx)
	if len(budgets)!=0 || len(expenses)!=0 { t.Fatal("Reset must clear all data") }
	tx, err := r.InsertExpense(ctx,domain.Transaction{Category:"Food",Amount:200})
	if err != nil || tx.ID != 1 { t.Fatalf("expected ID 1 after Reset, got %+v, %v",tx,err) }
}
