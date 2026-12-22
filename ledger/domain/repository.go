package domain

import (
	"context"
	"time"
)

type BudgetRepository interface {
	UpsertBudget(ctx context.Context, b Budget) error
	GetBudget(ctx context.Context, category string) (Budget, bool, error)
	ListBudgets(ctx context.Context) ([]Budget, error)
}

type ExpenseRepository interface {
	InsertExpense(ctx context.Context, tx Transaction) (Transaction, error)
	ListTransactions(ctx context.Context) ([]Transaction, error)
	SumByCategory(ctx context.Context, category string) (int64, error)
	ListCategories(ctx context.Context, from, to string) ([]string, error)
	SumByCategoryForPeriod(ctx context.Context, category, from, to string) (int64, error)
}

// CategoryTransaction выполняет операции одной категории атомарно.
type CategoryTransaction interface {
	WithinCategory(ctx context.Context, category string, fn func(BudgetRepository, ExpenseRepository) error) error
}

type ReportCache interface {
	Get(ctx context.Context, key string) (ReportSummary, bool, error)
	Set(ctx context.Context, key string, report ReportSummary, ttl time.Duration) error
}
