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
	r.budgets[b.Category] = b
	return nil
}

func (r *Repository) GetBudget(ctx context.Context, category string) (domain.Budget, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.budgets[category]
	return b, ok, nil
}

func (r *Repository) ListBudgets(ctx context.Context) ([]domain.Budget, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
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
	tx.ID = len(r.expenses) + 1
	r.expenses = append(r.expenses, tx)
	return tx, nil
}

func (r *Repository) ListTransactions(ctx context.Context) ([]domain.Transaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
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
	var cents int64
	for _, tx := range r.expenses {
		if tx.Category == category {
			cents += int64(math.Round(tx.Amount * 100))
		}
	}
	return cents, nil
}

func (r *Repository) GroupByCategory(ctx context.Context, from, to string) ([]domain.CategoryTotal, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	totals := map[string]int64{}
	for _, tx := range r.expenses {
		if tx.Date >= from && tx.Date <= to {
			totals[tx.Category] += int64(math.Round(tx.Amount * 100))
		}
	}
	result := make([]domain.CategoryTotal, 0, len(totals))
	for category, cents := range totals {
		result = append(result, domain.CategoryTotal{Category: category, Amount: float64(cents) / 100})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Category < result[j].Category })
	return result, nil
}

func (r *Repository) WithinCategory(ctx context.Context, category string, fn func(domain.BudgetRepository, domain.ExpenseRepository) error) error {
	r.operations.Lock()
	defer r.operations.Unlock()
	return fn(r, r)
}
