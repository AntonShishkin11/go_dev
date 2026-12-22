package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/AntonShishkin11/go_dev/ledger/domain"
	"github.com/AntonShishkin11/go_dev/ledger/internal/repository/memory"
)

func TestBulkImportMixed(t *testing.T) {
	s := newTestService(t)
	ctx := context.Background()
	if err := s.SetBudget(ctx, domain.Budget{Category: "Food", Limit: 1000}); err != nil {
		t.Fatal(err)
	}
	summary, err := s.ImportTransactions(ctx, []domain.Transaction{
		{Amount: 700, Category: "Food"},
		{Amount: -10, Category: "Food"},
		{Amount: 1200, Category: "Food"},
		{Amount: 50, Category: "Travel"},
	}, 4)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Accepted != 2 || summary.Rejected != 2 || len(summary.Errors) != 2 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	if summary.Errors[0].Index != 1 || summary.Errors[0].Error == "" ||
		summary.Errors[1].Index != 2 || summary.Errors[1].Error != "budget exceeded" {
		t.Fatalf("unexpected errors: %+v", summary.Errors)
	}
	if len(listTransactions(t, s)) != 2 {
		t.Fatal("only accepted items should be stored")
	}
}

func TestBulkImportConcurrentBudget(t *testing.T) {
	s := newTestService(t)
	ctx := context.Background()
	if err := s.SetBudget(ctx, domain.Budget{Category: "Food", Limit: 1000}); err != nil {
		t.Fatal(err)
	}
	transactions := make([]domain.Transaction, 50)
	for i := range transactions {
		transactions[i] = domain.Transaction{Category: "Food", Amount: 100}
	}
	summary, err := s.ImportTransactions(ctx, transactions, 8)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Accepted != 10 || summary.Rejected != 40 || len(summary.Errors) != 40 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	previousIndex := -1
	for _, item := range summary.Errors {
		if item.Index <= previousIndex || item.Index >= len(transactions) || item.Error != "budget exceeded" {
			t.Fatalf("incorrect error: %+v", item)
		}
		previousIndex = item.Index
	}
	list := listTransactions(t, s)
	if len(list) != 10 {
		t.Fatalf("expected 10 saved transactions, got %d", len(list))
	}
	var total float64
	for _, tx := range list {
		total += tx.Amount
	}
	if total != 1000 {
		t.Fatalf("budget exceeded: %v", total)
	}
}

type blockingImportTransactions struct {
	domain.CategoryTransaction
	started  chan string
	finished chan string
}

func (r *blockingImportTransactions) WithinCategory(ctx context.Context, category string, fn func(domain.BudgetRepository, domain.ExpenseRepository) error) error {
	if category == "Fast" {
		return r.CategoryTransaction.WithinCategory(ctx, category, fn)
	}
	r.started <- category
	<-ctx.Done()
	r.finished <- category
	return ctx.Err()
}

type bulkCallResult struct {
	summary domain.BulkImportSummary
	err     error
}

func TestBulkImportCanceledPartial(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	repo := memory.New()
	blocking := &blockingImportTransactions{
		CategoryTransaction: repo,
		started:             make(chan string, 1),
		finished:            make(chan string, 1),
	}
	s := New(repo, repo, blocking, nil)
	done := make(chan bulkCallResult, 1)
	go func() {
		summary, err := s.ImportTransactions(ctx, []domain.Transaction{
			{Category: "Fast", Amount: 100},
			{Category: "Slow", Amount: 100},
			{Category: "Fast", Amount: 200},
		}, 1)
		done <- bulkCallResult{summary: summary, err: err}
	}()

	select {
	case <-blocking.started:
		cancel()
	case <-time.After(2 * time.Second):
		t.Fatal("worker did not start")
	}
	select {
	case result := <-done:
		if !errors.Is(result.err, context.Canceled) {
			t.Fatalf("expected context cancellation, got %v", result.err)
		}
		summary := result.summary
		if summary.Accepted != 1 || summary.Rejected != 1 || len(summary.Errors) != 1 || summary.Errors[0].Index != 1 {
			t.Fatalf("unexpected partial summary: %+v", summary)
		}
		if len(blocking.finished) != 1 || len(listTransactions(t, s)) != 1 {
			t.Fatal("worker did not finish or unprocessed item was stored")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("import hung after cancellation")
	}
}

func TestBulkImportWorkersStartConcurrently(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	repo := memory.New()
	blocking := &blockingImportTransactions{
		CategoryTransaction: repo,
		started:             make(chan string, 3),
		finished:            make(chan string, 3),
	}
	s := New(repo, repo, blocking, nil)
	done := make(chan bulkCallResult, 1)
	go func() {
		summary, err := s.ImportTransactions(ctx, []domain.Transaction{
			{Category: "One", Amount: 10},
			{Category: "Two", Amount: 10},
			{Category: "Three", Amount: 10},
		}, 3)
		done <- bulkCallResult{summary: summary, err: err}
	}()
	for i := 0; i < 3; i++ {
		select {
		case <-blocking.started:
		case <-time.After(2 * time.Second):
			t.Fatal("workers did not start concurrently")
		}
	}
	cancel()
	select {
	case result := <-done:
		if !errors.Is(result.err, context.Canceled) || result.summary.Rejected != 3 || len(blocking.finished) != 3 {
			t.Fatalf("unexpected result after cancellation: %+v", result)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("workers did not finish")
	}
}

func TestBulkImportEmptyAndInvalidWorkers(t *testing.T) {
	s := newTestService(t)
	ctx := context.Background()
	summary, err := s.ImportTransactions(ctx, nil, DefaultBulkWorkers)
	if err != nil || summary.Accepted != 0 || summary.Rejected != 0 || summary.Errors == nil {
		t.Fatalf("unexpected empty import: %+v, %v", summary, err)
	}
	for _, workers := range []int{0, -1, MaxBulkWorkers + 1} {
		var invalid *domain.ValidationError
		if _, err := s.ImportTransactions(ctx, nil, workers); !errors.As(err, &invalid) {
			t.Fatalf("expected validation error, got %v", err)
		}
	}
}
