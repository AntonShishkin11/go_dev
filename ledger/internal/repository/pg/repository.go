package pg

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/AntonShishkin11/go_dev/ledger/domain"
)

type queryer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type Budgets struct{ db queryer }
type Expenses struct{ db queryer }
type Transactions struct{ db *sql.DB }

func NewBudgets(db *sql.DB) *Budgets { return &Budgets{db: db} }
func NewExpenses(db *sql.DB) *Expenses { return &Expenses{db: db} }
func NewTransactions(db *sql.DB) *Transactions { return &Transactions{db: db} }

func (r *Budgets) UpsertBudget(ctx context.Context, b domain.Budget) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO budgets (category, limit_amount)
		VALUES ($1, $2::text::numeric)
		ON CONFLICT (category) DO UPDATE SET limit_amount = EXCLUDED.limit_amount`,
		b.Category, strconv.FormatFloat(b.Limit, 'f', 2, 64))
	return err
}

func (r *Budgets) GetBudget(ctx context.Context, category string) (domain.Budget, bool, error) {
	var b domain.Budget
	err := r.db.QueryRowContext(ctx, "SELECT category, limit_amount FROM budgets WHERE category=$1", category).
		Scan(&b.Category, &b.Limit)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Budget{}, false, nil
	}
	return b, err == nil, err
}

func (r *Budgets) ListBudgets(ctx context.Context) ([]domain.Budget, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT category, limit_amount FROM budgets ORDER BY category")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []domain.Budget{}
	for rows.Next() {
		var b domain.Budget
		if err := rows.Scan(&b.Category, &b.Limit); err != nil {
			return nil, err
		}
		result = append(result, b)
	}
	return result, rows.Err()
}

func (r *Expenses) InsertExpense(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO expenses (amount, category, description, date)
		VALUES ($1::text::numeric, $2, $3, $4::text::date)
		RETURNING id, amount`,
		strconv.FormatFloat(tx.Amount, 'f', 2, 64), tx.Category, tx.Description, tx.Date).
		Scan(&tx.ID, &tx.Amount)
	return tx, err
}

func (r *Expenses) ListTransactions(ctx context.Context) ([]domain.Transaction, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, amount, category, COALESCE(description, ''), date
		FROM expenses ORDER BY date DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []domain.Transaction{}
	for rows.Next() {
		var tx domain.Transaction
		var date time.Time
		if err := rows.Scan(&tx.ID, &tx.Amount, &tx.Category, &tx.Description, &date); err != nil {
			return nil, err
		}
		tx.Date = date.Format("2006-01-02")
		result = append(result, tx)
	}
	return result, rows.Err()
}

func (r *Expenses) SumByCategory(ctx context.Context, category string) (int64, error) {
	var cents int64
	err := r.db.QueryRowContext(ctx,
		"SELECT (COALESCE(SUM(amount), 0) * 100)::bigint FROM expenses WHERE category=$1",
		category).Scan(&cents)
	return cents, err
}

func (r *Expenses) ListCategories(ctx context.Context, from, to string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT category FROM expenses
		WHERE date BETWEEN $1::text::date AND $2::text::date
		ORDER BY category`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []string{}
	for rows.Next() {
		var category string
		if err := rows.Scan(&category); err != nil {
			return nil, err
		}
		result = append(result, category)
	}
	return result, rows.Err()
}

func (r *Expenses) SumByCategoryForPeriod(ctx context.Context, category, from, to string) (int64, error) {
	var cents int64
	err := r.db.QueryRowContext(ctx, `
		SELECT (COALESCE(SUM(amount), 0) * 100)::bigint FROM expenses
		WHERE category=$1 AND date BETWEEN $2::text::date AND $3::text::date`,
		category, from, to).Scan(&cents)
	return cents, err
}

func (r *Transactions) WithinCategory(ctx context.Context, category string, fn func(domain.BudgetRepository, domain.ExpenseRepository) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Одна категория проверяется и обновляется последовательно даже из разных процессов.
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext($1)::bigint)", category); err != nil {
		return err
	}
	if err := fn(&Budgets{db: tx}, &Expenses{db: tx}); err != nil {
		return err
	}
	return tx.Commit()
}

var (
	_ domain.BudgetRepository = (*Budgets)(nil)
	_ domain.ExpenseRepository = (*Expenses)(nil)
	_ domain.CategoryTransaction = (*Transactions)(nil)
)
