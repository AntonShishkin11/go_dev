package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/AntonShishkin11/go_dev/ledger/domain"
	"github.com/AntonShishkin11/go_dev/ledger/internal/repository/memory"
)

func newTestService(t *testing.T) *Ledger {
	t.Helper()
	r := memory.New()
	t.Cleanup(r.Reset)
	return New(r, r, r, nil)
}

func listTransactions(t *testing.T, s *Ledger) []domain.Transaction {
	t.Helper()
	list, err := s.ListTransactions(context.Background())
	if err != nil { t.Fatal(err) }
	return list
}

func listBudgets(t *testing.T, s *Ledger) []domain.Budget {
	t.Helper()
	list, err := s.ListBudgets(context.Background())
	if err != nil { t.Fatal(err) }
	return list
}

func TestTransactions(t *testing.T) {
	s := newTestService(t)
	ctx := context.Background()
	if _, err := s.AddTransaction(ctx, domain.Transaction{Amount: 0}); err == nil {
		t.Fatal("expected invalid transaction")
	}
	first, err := s.AddTransaction(ctx, domain.Transaction{Amount: 100, Category: "Food", Date: "2026-12-22"})
	if err != nil || first.ID != 1 { t.Fatalf("first: %+v, %v", first, err) }
	second, err := s.AddTransaction(ctx, domain.Transaction{Amount: 200, Category: "Transport", Date: "2026-12-22"})
	if err != nil || second.ID != 2 { t.Fatalf("second: %+v, %v", second, err) }
	list := listTransactions(t, s)
	if len(list) != 2 || list[0].ID != 2 || list[1].ID != 1 || list[0].Amount != 200 {
		t.Fatalf("unexpected transactions: %+v", list)
	}
	list[0].Amount = 0
	if listTransactions(t,s)[0].Amount != 200 { t.Fatal("storage changed") }
}

func TestBudgetLimit(t *testing.T) {
	ctx := context.Background()
	t.Run("within_limit_and_exceeded", func(t *testing.T) {
		s := newTestService(t)
		if err := s.SetBudget(ctx, domain.Budget{Category: "Food", Limit: 5000}); err != nil { t.Fatal(err) }
		if _, err := s.AddTransaction(ctx, domain.Transaction{Category: "Food", Amount: 3000}); err != nil { t.Fatal(err) }
		if _, err := s.AddTransaction(ctx, domain.Transaction{Category: "Food", Amount: 2500}); !errors.Is(err, domain.ErrBudgetExceeded) {
			t.Fatalf("expected budget exceeded, got %v", err)
		}
		if len(listTransactions(t,s)) != 1 { t.Fatal("rejected transaction was stored") }
	})
	t.Run("exact_limit", func(t *testing.T) {
		s := newTestService(t)
		if err := s.SetBudget(ctx, domain.Budget{Category: "Food", Limit: 0.30}); err != nil { t.Fatal(err) }
		for _, amount := range []float64{0.10, 0.20} {
			if _, err := s.AddTransaction(ctx, domain.Transaction{Category: "Food", Amount: amount}); err != nil { t.Fatal(err) }
		}
		if _, err := s.AddTransaction(ctx, domain.Transaction{Category: "Food", Amount: 0.01}); !errors.Is(err, domain.ErrBudgetExceeded) {
			t.Fatalf("expected budget exceeded, got %v", err)
		}
		if len(listTransactions(t,s)) != 2 { t.Fatal("expected two transactions") }
	})
	t.Run("category_without_budget", func(t *testing.T) {
		s := newTestService(t)
		if _, err := s.AddTransaction(ctx, domain.Transaction{Category: "Transport", Amount: 6000}); err != nil { t.Fatal(err) }
		if len(listTransactions(t,s)) != 1 { t.Fatal("expected one transaction") }
	})
	t.Run("update_budget", func(t *testing.T) {
		s := newTestService(t)
		if err := s.SetBudget(ctx, domain.Budget{Category: "Food", Limit: 1000}); err != nil { t.Fatal(err) }
		if _, err := s.AddTransaction(ctx, domain.Transaction{Category: "Food", Amount: 1000}); err != nil { t.Fatal(err) }
		if _, err := s.AddTransaction(ctx, domain.Transaction{Category: "Food", Amount: 500}); !errors.Is(err, domain.ErrBudgetExceeded) { t.Fatal(err) }
		if err := s.SetBudget(ctx, domain.Budget{Category: "Food", Limit: 1500}); err != nil { t.Fatal(err) }
		tx, err := s.AddTransaction(ctx, domain.Transaction{Category: "Food", Amount: 500})
		if err != nil || tx.ID != 2 { t.Fatalf("unexpected transaction: %+v %v", tx, err) }
	})
}

func TestInvalidDataNotStored(t *testing.T) {
	s := newTestService(t)
	ctx := context.Background()
	for _, tx := range []domain.Transaction{
		{Amount: -100, Category: "Food"}, {Amount: 100},
		{Amount: 100, Category: "Food", Date: "invalid"},
	} {
		var invalid *domain.ValidationError
		if _, err := s.AddTransaction(ctx, tx); !errors.As(err, &invalid) { t.Fatalf("expected validation error, got %v", err) }
	}
	if len(listTransactions(t,s)) != 0 { t.Fatal("invalid transaction saved") }
	if err := s.SetBudget(ctx, domain.Budget{Category: "Food", Limit: 5000}); err != nil { t.Fatal(err) }
	for _, b := range []domain.Budget{{Category:"Food", Limit:0}, {Limit:100}} {
		var invalid *domain.ValidationError
		if err := s.SetBudget(ctx,b); !errors.As(err,&invalid) { t.Fatalf("expected validation error, got %v",err) }
	}
	list := listBudgets(t,s)
	if len(list)!=1 || list[0].Limit!=5000 { t.Fatalf("invalid budget saved: %+v",list) }
}

func TestListBudgets(t *testing.T) {
	s := newTestService(t)
	ctx := context.Background()
	for _, b := range []domain.Budget{{Category:"Transport",Limit:2000},{Category:"Food",Limit:5000}} {
		if err := s.SetBudget(ctx,b); err != nil { t.Fatal(err) }
	}
	list := listBudgets(t,s)
	if len(list)!=2 || list[0].Category!="Food" || list[1].Category!="Transport" { t.Fatalf("unexpected budgets: %+v", list) }
	list[0].Limit=0
	if listBudgets(t,s)[0].Limit!=5000 { t.Fatal("storage changed") }
}

func TestLoadBudgets(t *testing.T) {
	s := newTestService(t)
	ctx := context.Background()
	if err := s.LoadBudgets(ctx, strings.NewReader(`[{"category":"Food","limit":5000},{"category":"Transport","limit":2000}]`)); err != nil { t.Fatal(err) }
	if err := s.LoadBudgets(ctx, strings.NewReader(`[{"category":"Food","limit":6000}]`)); err != nil { t.Fatal(err) }
	list := listBudgets(t,s)
	if len(list)!=2 || list[0].Limit!=6000 || list[1].Limit!=2000 { t.Fatalf("unexpected budgets: %+v",list) }
	for _, data := range []string{`[{"category":"Food","limit":}`, "null", `[{"category":"Food","limit":7000},{"category":"Transport","limit":0}]`} {
		if err := s.LoadBudgets(ctx, strings.NewReader(data)); err == nil { t.Fatalf("expected error for %s",data) }
	}
	if listBudgets(t,s)[0].Limit!=6000 { t.Fatal("invalid load changed budgets") }
	readErr := errors.New("read error")
	if err := s.LoadBudgets(ctx, iotest.ErrReader(readErr)); !errors.Is(err,readErr) { t.Fatalf("expected wrapped error, got %v",err) }
}

type testCache struct {
	value domain.ReportSummary
	found bool
	gets, sets int
	key string
	ttl time.Duration
}

func (c *testCache) Get(ctx context.Context,key string)(domain.ReportSummary,bool,error) {
	c.gets++
	if key != c.key { return domain.ReportSummary{}, false, nil }
	return c.value,c.found,nil
}

func (c *testCache) Set(ctx context.Context,key string,report domain.ReportSummary,ttl time.Duration)error {
	c.sets++
	c.value,c.found,c.key,c.ttl=report,true,key,ttl
	return nil
}

func TestReport(t *testing.T) {
	ctx := context.Background()
	repo := memory.New()
	t.Cleanup(repo.Reset)
	cache := &testCache{}
	s := New(repo,repo,repo,cache)
	for _, tx := range []domain.Transaction{
		{Amount:100,Category:"Food",Date:"2026-12-20"},
		{Amount:200,Category:"Food",Date:"2026-12-21"},
		{Amount:50,Category:"Transport",Date:"2026-12-22"},
		{Amount:900,Category:"Food",Date:"2026-12-01"},
	} {
		if _,err:=s.AddTransaction(ctx,tx);err!=nil { t.Fatal(err) }
	}
	for i:=0;i<2;i++ {
		report,err:=s.GetReportSummary(ctx,"2026-12-20","2026-12-22")
		if err!=nil || report.Total!=350 || len(report.Categories)!=2 || report.Categories[0].Amount!=300 {
			t.Fatalf("unexpected report: %+v, %v",report,err)
		}
	}
	if cache.gets!=2 || cache.sets!=1 || cache.ttl!=30*time.Second {
		t.Fatalf("unexpected cache behavior: %+v",cache)
	}
}
