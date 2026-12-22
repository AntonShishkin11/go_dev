package memory

import (
	"context"
	"math"
	"sort"
	"sync"

	"github.com/AntonShishkin11/go_dev/ledger/domain"
)

type Repository struct {
	mu           sync.Mutex
	operations   sync.Mutex
	budgets      map[string]domain.Budget
	expenses     []domain.Transaction
}

func New() *Repository {
	return &Repository{budgets: map[string]domain.Budget{}, expenses: []domain.Transaction{}}
}

func (r *Repository) Reset() {
	r.operations.Lock()
	defer r.operations.Unlock()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.budgets = map[string]domain.Budget{}
	r.expenses = []domain.Transaction{}
}

func (r *Repository) UpsertBudget(ctx context.Context, b domain.Budget) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	r.budgets[b.Category] = b
	return nil
}

func (r *Repository) GetBudget(ctx context.Context, category string) (domain.Budget, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return domain.Budget{}, false, err
	}
	b, ok := r.budgets[category]
	return b, ok, nil
}

func (r *Repository) ListBudgets(ctx context.Context) ([]domain.Budget, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	result := make([]domain.Budget, 0, len(r.budgets))
	for _, b := range r.budgets {
		result = append(result, b)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Category < result[j].Category })
	return result, nil
}

func (r *Repository) InsertExpense(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return domain.Transaction{}, err
	}
	tx.ID = len(r.expenses) + 1
	r.expenses = append(r.expenses, tx)
	return tx, nil
}

func (r *Repository) ListTransactions(ctx context.Context) ([]domain.Transaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	result := append([]domain.Transaction{}, r.expenses...)
	sort.Slice(result, func(i, j int) bool {
		if result[i].Date == result[j].Date {
			return result[i].ID > result[j].ID
		}
		return result[i].Date > result[j].Date
	})
	return result, nil
}

func (r *Repository) SumByCategory(ctx context.Context, category string) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	var cents int64
	for _, tx := range r.expenses {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if tx.Category == category {
			cents += int64(math.Round(tx.Amount * 100))
		}
	}
	return cents, nil
}

func (r *Repository) ListCategories(ctx context.Context, from, to string) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	seen := map[string]bool{}
	for _, tx := range r.expenses {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if tx.Date >= from && tx.Date <= to {
			seen[tx.Category] = true
		}
	}
	result := make([]string, 0, len(seen))
	for category := range seen {
		result = append(result, category)
	}
	sort.Strings(result)
	return result, ctx.Err()
}

func (r *Repository) SumByCategoryForPeriod(ctx context.Context, category, from, to string) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var cents int64
	for _, tx := range r.expenses {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if tx.Category == category && tx.Date >= from && tx.Date <= to {
			cents += int64(math.Round(tx.Amount * 100))
		}
	}
	return cents, ctx.Err()
}

func (r *Repository) WithinCategory(ctx context.Context, category string, fn func(domain.BudgetRepository, domain.ExpenseRepository) error) error {
	r.operations.Lock()
	defer r.operations.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	return fn(r, r)
}
