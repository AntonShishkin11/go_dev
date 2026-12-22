package ledger

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"sort"
	"time"

	"github.com/redis/go-redis/v9"
)

type CategoryTotal struct {
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
}

type ReportSummary struct {
	From       string          `json:"from"`
	To         string          `json:"to"`
	Total      float64         `json:"total"`
	Categories []CategoryTotal `json:"categories"`
}

func ValidateReportPeriod(from, to string) error {
	start, err := time.Parse("2006-01-02", from)
	if err != nil {
		return errors.New("from must be YYYY-MM-DD")
	}
	end, err := time.Parse("2006-01-02", to)
	if err != nil {
		return errors.New("to must be YYYY-MM-DD")
	}
	if end.Before(start) {
		return errors.New("from must not be after to")
	}
	return nil
}

func (s *PostgresStore) GetReportSummary(ctx context.Context, from, to string) (ReportSummary, error) {
	if err := ValidateReportPeriod(from, to); err != nil {
		return ReportSummary{}, err
	}

	key := fmt.Sprintf("report:summary:%s:%s", from, to)
	data, err := s.cache.Get(ctx, key).Bytes()
	if err == nil {
		var report ReportSummary
		if err := json.Unmarshal(data, &report); err == nil {
			log.Println("report cache hit:", key)
			return report, nil
		}
	} else if !errors.Is(err, redis.Nil) {
		log.Println("Redis read error:", err)
	}
	log.Println("report cache miss:", key)

	rows, err := s.db.QueryContext(ctx, `
		SELECT category, SUM(amount)
		FROM expenses
		WHERE date BETWEEN $1::text::date AND $2::text::date
		GROUP BY category ORDER BY category`, from, to)
	if err != nil {
		return ReportSummary{}, err
	}
	defer rows.Close()

	report := ReportSummary{From: from, To: to, Categories: []CategoryTotal{}}
	for rows.Next() {
		var item CategoryTotal
		if err := rows.Scan(&item.Category, &item.Amount); err != nil {
			return ReportSummary{}, err
		}
		report.Total += item.Amount
		report.Categories = append(report.Categories, item)
	}
	if err := rows.Err(); err != nil {
		return ReportSummary{}, err
	}
	report.Total = math.Round(report.Total*100) / 100

	data, err = json.Marshal(report)
	if err != nil {
		return ReportSummary{}, err
	}
	if err := s.cache.Set(ctx, key, data, 30*time.Second).Err(); err != nil {
		log.Println("Redis write error:", err)
	}
	return report, nil
}

// MemoryBackend нужен для прежних тестов HTTP без запуска PostgreSQL и Redis.
type MemoryBackend struct {
	*Store
}

func (s MemoryBackend) ListBudgets() ([]Budget, error) {
	return s.Store.ListBudgets(), nil
}

func (s MemoryBackend) ListTransactions() ([]Transaction, error) {
	return s.Store.ListTransactions(), nil
}

func (s MemoryBackend) GetReportSummary(ctx context.Context, from, to string) (ReportSummary, error) {
	if err := ValidateReportPeriod(from, to); err != nil {
		return ReportSummary{}, err
	}
	totals := map[string]float64{}
	for _, tx := range s.Store.ListTransactions() {
		if tx.Date >= from && tx.Date <= to {
			totals[tx.Category] += tx.Amount
		}
	}
	report := ReportSummary{From: from, To: to, Categories: []CategoryTotal{}}
	for category, amount := range totals {
		amount = math.Round(amount*100) / 100
		report.Total += amount
		report.Categories = append(report.Categories, CategoryTotal{Category: category, Amount: amount})
	}
	sort.Slice(report.Categories, func(i, j int) bool {
		return report.Categories[i].Category < report.Categories[j].Category
	})
	report.Total = math.Round(report.Total*100) / 100
	return report, nil
}
