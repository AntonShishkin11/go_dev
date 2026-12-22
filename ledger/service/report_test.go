package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/AntonShishkin11/go_dev/ledger/domain"
	"github.com/AntonShishkin11/go_dev/ledger/internal/repository/memory"
)

type blockingExpenses struct {
	domain.ExpenseRepository
	started  chan string
	finished chan string
}

func (r *blockingExpenses) ListCategories(ctx context.Context, from, to string) ([]string, error) {
	return []string{"Food", "Study"}, ctx.Err()
}

func (r *blockingExpenses) SumByCategoryForPeriod(ctx context.Context, category, from, to string) (int64, error) {
	r.started <- category
	<-ctx.Done()
	r.finished <- category
	return 0, ctx.Err()
}

func TestReportCancelsAllWorkers(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	repo := memory.New()
	expenses := &blockingExpenses{
		ExpenseRepository: repo,
		started:           make(chan string, 2),
		finished:          make(chan string, 2),
	}
	svc := New(repo, expenses, repo, nil)
	result := make(chan error, 1)
	go func() {
		_, err := svc.GetReportSummary(ctx, "2026-12-01", "2026-12-31")
		result <- err
	}()

	// Обе категории должны начать расчёт до отмены: последовательный код не пройдёт тест.
	started := make(map[string]bool)
	for i := 0; i < 2; i++ {
		select {
		case category := <-expenses.started:
			started[category] = true
		case <-time.After(2 * time.Second):
			t.Fatal("category workers did not start concurrently")
		}
	}
	if len(started) != 2 {
		t.Fatal("expected two different categories")
	}
	cancel()

	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
		if len(expenses.finished) != 2 {
			t.Fatal("report returned before both workers finished")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("report did not finish after cancellation")
	}
}

func TestReportDeadline(t *testing.T) {
	repo := memory.New()
	cache := &testCache{}
	svc := New(repo, repo, repo, cache, WithReportTestDelay(time.Second))
	_, err := svc.AddTransaction(context.Background(), domain.Transaction{
		Amount: 700, Category: "Food", Date: "2026-12-22",
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	report, err := svc.GetReportSummary(ctx, "2026-12-01", "2026-12-31")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
	if len(report.Categories) != 0 || report.Total != 0 || cache.sets != 0 {
		t.Fatal("canceled report must not return or cache partial data")
	}
}
