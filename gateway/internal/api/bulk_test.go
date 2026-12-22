package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/AntonShishkin11/go_dev/ledger/app"
	"github.com/AntonShishkin11/go_dev/ledger/domain"
	"github.com/AntonShishkin11/go_dev/ledger/service"
)

func TestBulkTransactions(t *testing.T) {
	h := newTestHandler(t)
	request(t, h, "POST", "/api/budgets", `{"category":"Food","limit":1000}`, http.StatusCreated)

	w := request(t, h, "POST", "/api/transactions/bulk?workers=4", `[
		{"amount":700,"category":"Food","date":"2026-12-22"},
		{"amount":-10,"category":"Food"},
		{"amount":1200,"category":"Food"},
		{"amount":50,"category":"Study","date":"2026-12-22"}
	]`, http.StatusOK)
	var summary domain.BulkImportSummary
	if err := json.Unmarshal(w.Body.Bytes(), &summary); err != nil {
		t.Fatal(err)
	}
	if summary.Accepted != 2 || summary.Rejected != 2 || len(summary.Errors) != 2 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	if summary.Errors[0].Index != 1 || summary.Errors[0].Error == "" || summary.Errors[1].Index != 2 || summary.Errors[1].Error != "budget exceeded" {
		t.Fatalf("unexpected errors: %+v", summary.Errors)
	}

	w = request(t, h, "GET", "/api/transactions", "", http.StatusOK)
	var transactions []TransactionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &transactions); err != nil || len(transactions) != 2 {
		t.Fatalf("unexpected stored transactions: %s", w.Body.String())
	}
}

func TestBulkInput(t *testing.T) {
	h := newTestHandler(t)
	for _, tc := range []struct {
		name  string
		query string
		body  string
	}{
		{"bad_json", "", "["},
		{"object", "", `{"amount":100,"category":"Food"}`},
		{"null", "", "null"},
		{"zero_workers", "?workers=0", "[]"},
		{"negative_workers", "?workers=-2", "[]"},
		{"too_many_workers", "?workers=100", "[]"},
		{"invalid_workers", "?workers=abc", "[]"},
		{"empty_workers", "?workers=", "[]"},
		{"duplicate_workers", "?workers=2&workers=3", "[]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := request(t, h, "POST", "/api/transactions/bulk"+tc.query, tc.body, http.StatusBadRequest)
			checkError(t, w, "")
		})
	}
	w := request(t, h, "POST", "/api/transactions/bulk", "[]", http.StatusOK)
	var summary domain.BulkImportSummary
	if err := json.Unmarshal(w.Body.Bytes(), &summary); err != nil || summary.Errors == nil || summary.Accepted != 0 || summary.Rejected != 0 {
		t.Fatalf("unexpected empty import: %s", w.Body.String())
	}
	w = request(t, h, "GET", "/api/transactions/bulk", "", http.StatusMethodNotAllowed)
	checkError(t, w, "method not allowed")
	if w.Header().Get("Allow") != "POST" {
		t.Fatal("expected Allow: POST")
	}
	w = request(t, h, "POST", "/api/transactions/bulk", `[{"amount":10,"category":"Study"}]`, http.StatusOK)
	if err := json.Unmarshal(w.Body.Bytes(), &summary); err != nil || summary.Accepted != 1 || summary.Rejected != 0 {
		t.Fatalf("unexpected default worker import: %s", w.Body.String())
	}
}

type slowBulkService struct {
	service.Service
	finished chan struct{}
}

func (s slowBulkService) ImportTransactions(ctx context.Context, transactions []domain.Transaction, workers int) (domain.BulkImportSummary, error) {
	defer close(s.finished)
	<-ctx.Done()
	return domain.BulkImportSummary{Accepted: 1}, ctx.Err()
}

func TestBulkTimeout(t *testing.T) {
	svc, closeFn := app.NewMemory()
	t.Cleanup(closeFn)
	finished := make(chan struct{})
	h := NewHandlerWithTimeout(slowBulkService{Service: svc, finished: finished}, 100*time.Millisecond)
	w := request(t, h, "POST", "/api/transactions/bulk", `[{"amount":100,"category":"Food"}]`, http.StatusGatewayTimeout)
	checkError(t, w, "request timeout")
	select {
	case <-finished:
	default:
		t.Fatal("import handler returned before cancellation completed")
	}
}
