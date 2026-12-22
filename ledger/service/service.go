package service

import (
	"context"
	"math"
	"time"

	"github.com/AntonShishkin11/go_dev/ledger/domain"
)

type Service interface {
	AddTransaction(context.Context, domain.Transaction) (domain.Transaction, error)
	ImportTransactions(context.Context, []domain.Transaction, int) (domain.BulkImportSummary, error)
	ListTransactions(context.Context) ([]domain.Transaction, error)
	SetBudget(context.Context, domain.Budget) error
	ListBudgets(context.Context) ([]domain.Budget, error)
	GetReportSummary(context.Context, string, string) (domain.ReportSummary, error)
}

type Ledger struct {
	budgets         domain.BudgetRepository
	expenses        domain.ExpenseRepository
	tx              domain.CategoryTransaction
	cache           domain.ReportCache
	reportTestDelay time.Duration
}

func New(budgets domain.BudgetRepository, expenses domain.ExpenseRepository, tx domain.CategoryTransaction, cache domain.ReportCache, options ...Option) *Ledger {
	s := &Ledger{budgets: budgets, expenses: expenses, tx: tx, cache: cache}
	for _, option := range options {
		option(s)
	}
	return s
}

type Option func(*Ledger)

// WithReportTestDelay включает задержку только для демонстрации отмены.
func WithReportTestDelay(delay time.Duration) Option {
	return func(s *Ledger) { s.reportTestDelay = delay }
}

func (s *Ledger) SetBudget(ctx context.Context, b domain.Budget) error {
	if err := b.Validate(); err != nil {
		return &domain.ValidationError{Err: err}
	}
	return s.tx.WithinCategory(ctx, b.Category, func(budgets domain.BudgetRepository, _ domain.ExpenseRepository) error {
		return budgets.UpsertBudget(ctx, b)
	})
}

func (s *Ledger) ListBudgets(ctx context.Context) ([]domain.Budget, error) {
	return s.budgets.ListBudgets(ctx)
}

func (s *Ledger) AddTransaction(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	if err := tx.Validate(); err != nil {
		return domain.Transaction{}, &domain.ValidationError{Err: err}
	}
	if tx.Date == "" {
		tx.Date = time.Now().Format("2006-01-02")
	}

	var created domain.Transaction
	err := s.tx.WithinCategory(ctx, tx.Category, func(budgets domain.BudgetRepository, expenses domain.ExpenseRepository) error {
		b, exists, err := budgets.GetBudget(ctx, tx.Category)
		if err != nil {
			return err
		}
		if exists {
			spent, err := expenses.SumByCategory(ctx, tx.Category)
			if err != nil {
				return err
			}
			limit := int64(math.Round(b.Limit * 100))
			amount := int64(math.Round(tx.Amount * 100))
			if spent > limit-amount {
				return domain.ErrBudgetExceeded
			}
		}

		created, err = expenses.InsertExpense(ctx, tx)
		return err
	})
	if err != nil {
		return domain.Transaction{}, err
	}
	return created, nil
}

func (s *Ledger) ListTransactions(ctx context.Context) ([]domain.Transaction, error) {
	return s.expenses.ListTransactions(ctx)
}

var _ Service = (*Ledger)(nil)
