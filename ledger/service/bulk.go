package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sort"
	"sync"
	"sync/atomic"

	"github.com/AntonShishkin11/go_dev/ledger/domain"
)

const (
	DefaultBulkWorkers = 4
	MaxBulkWorkers     = 32
)

type importJob struct {
	index int
	tx    domain.Transaction
}

type importResult struct {
	index int
	err   error
}

// ImportTransactions обрабатывает независимые транзакции пулом воркеров.
// При отмене возвращает сводку уже обработанных заданий и ошибку контекста.
func (s *Ledger) ImportTransactions(ctx context.Context, transactions []domain.Transaction, workers int) (domain.BulkImportSummary, error) {
	summary := domain.BulkImportSummary{Errors: []domain.BulkImportError{}}
	if workers < 1 || workers > MaxBulkWorkers {
		return summary, &domain.ValidationError{Err: fmt.Errorf("workers must be between 1 and %d", MaxBulkWorkers)}
	}
	if err := ctx.Err(); err != nil {
		return summary, err
	}
	if len(transactions) == 0 {
		return summary, nil
	}

	jobs := make(chan importJob)
	results := make(chan importResult, workers)
	collected := make(chan domain.BulkImportSummary, 1)
	var wg sync.WaitGroup
	var accepted, rejected atomic.Int64

	// Только коллектор изменяет срез ошибок.
	go func() {
		resultSummary := domain.BulkImportSummary{Errors: []domain.BulkImportError{}}
		for result := range results {
			if result.err != nil {
				resultSummary.Errors = append(resultSummary.Errors, domain.BulkImportError{
					Index: result.index,
					Error: importErrorMessage(result.err),
				})
			}
		}
		resultSummary.Accepted = accepted.Load()
		resultSummary.Rejected = rejected.Load()
		sort.Slice(resultSummary.Errors, func(i, j int) bool {
			return resultSummary.Errors[i].Index < resultSummary.Errors[j].Index
		})
		collected <- resultSummary
	}()

	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobs:
					if !ok || ctx.Err() != nil {
						return
					}

					// Обычная бизнес-логика: валидация, проверка бюджета, транзакция БД.
					_, err := s.AddTransaction(ctx, job.tx)
					if err != nil {
						rejected.Add(1)
					} else {
						accepted.Add(1)
					}
					// Коллектор работает до закрытия results, поэтому не теряем
					// результат уже начатой операции даже при отмене контекста.
					results <- importResult{index: job.index, err: err}
				}
			}
		}()
	}

sendJobs:
	for index, tx := range transactions {
		select {
		case <-ctx.Done():
			break sendJobs
		case jobs <- importJob{index: index, tx: tx}:
		}
	}
	close(jobs)
	wg.Wait()
	close(results)
	summary = <-collected
	return summary, ctx.Err()
}

func importErrorMessage(err error) string {
	var invalid *domain.ValidationError
	switch {
	case errors.As(err, &invalid):
		return invalid.Error()
	case errors.Is(err, domain.ErrBudgetExceeded):
		return domain.ErrBudgetExceeded.Error()
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return "request timeout"
	default:
		log.Println("Bulk import error:", err)
		return "internal server error"
	}
}
