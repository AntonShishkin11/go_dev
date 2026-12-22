package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"sync"
	"time"

	"github.com/AntonShishkin11/go_dev/ledger/domain"
)

func (s *Ledger) GetReportSummary(ctx context.Context, from, to string) (domain.ReportSummary, error) {
	if err := ctx.Err(); err != nil {
		return domain.ReportSummary{}, err
	}
	if err := domain.ValidateReportPeriod(from, to); err != nil {
		return domain.ReportSummary{}, &domain.ValidationError{Err: err}
	}

	key := fmt.Sprintf("report:summary:%s:%s", from, to)
	useCache := s.cache != nil && s.reportTestDelay == 0
	if useCache {
		report, found, err := s.cache.Get(ctx, key)
		if ctx.Err() != nil {
			return domain.ReportSummary{}, ctx.Err()
		}
		if err == nil && found {
			log.Println("report cache hit:", key)
			return report, nil
		}
		if err != nil {
			log.Println("Redis read error:", err)
		}
		log.Println("report cache miss:", key)
	}

	report, err := s.calculateReport(ctx, from, to)
	if err != nil {
		return domain.ReportSummary{}, err
	}
	if useCache {
		if err := s.cache.Set(ctx, key, report, 30*time.Second); err != nil {
			log.Println("Redis write error:", err)
		}
	}
	if err := ctx.Err(); err != nil {
		return domain.ReportSummary{}, err
	}
	return report, nil
}

func (s *Ledger) calculateReport(ctx context.Context, from, to string) (domain.ReportSummary, error) {
	workCtx, cancel := context.WithCancel(ctx)

	heartbeatDone := make(chan struct{})
	go reportHeartbeat(workCtx, heartbeatDone)
	defer func() {
		cancel()
		<-heartbeatDone
		if err := ctx.Err(); err != nil {
			log.Println("report calculation canceled:", err)
		}
	}()

	categories, err := s.expenses.ListCategories(workCtx, from, to)
	if err != nil {
		return domain.ReportSummary{}, err
	}

	// Каждая горутина записывает только в свой элемент срезов.
	amounts := make([]int64, len(categories))
	errs := make([]error, len(categories))
	var wg sync.WaitGroup

	for i, category := range categories {
		wg.Add(1)
		go func(index int, name string) {
			defer wg.Done()
			if err := waitDelay(workCtx, s.reportTestDelay); err != nil {
				errs[index] = err
				cancel()
				return
			}
			amounts[index], errs[index] = s.expenses.SumByCategoryForPeriod(workCtx, name, from, to)
			if errs[index] != nil {
				cancel()
			}
		}(i, category)
	}
	wg.Wait()

	if err := ctx.Err(); err != nil {
		return domain.ReportSummary{}, err
	}
	// Сначала возвращаем исходную ошибку, а не отмену соседней горутины.
	for _, err := range errs {
		if err != nil && !errors.Is(err, context.Canceled) {
			return domain.ReportSummary{}, err
		}
	}
	for _, err := range errs {
		if err != nil {
			return domain.ReportSummary{}, err
		}
	}

	report := domain.ReportSummary{From: from, To: to, Categories: make([]domain.CategoryTotal, 0, len(categories))}
	for i, category := range categories {
		amount := float64(amounts[i]) / 100
		report.Categories = append(report.Categories, domain.CategoryTotal{Category: category, Amount: amount})
		report.Total += amount
	}
	report.Total = math.Round(report.Total*100) / 100
	return report, nil
}

func reportHeartbeat(ctx context.Context, done chan<- struct{}) {
	ticker := time.NewTicker(400 * time.Millisecond)
	defer func() {
		ticker.Stop()
		log.Println("report heartbeat stopped")
		close(done)
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			log.Println("report calculation in progress")
		}
	}
}

func waitDelay(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ctx.Err()
	}
}
