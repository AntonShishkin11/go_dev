package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ledger "github.com/AntonShishkin11/go_dev/ledger/domain"
	"github.com/AntonShishkin11/go_dev/ledger/app"
	"github.com/AntonShishkin11/go_dev/ledger/service"
)

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	svc, closeFn := app.NewMemory()
	t.Cleanup(closeFn)
	return NewHandler(svc)
}

func request(t *testing.T, h http.Handler, method, path, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s %s: expected %d, got %d: %s", method, path, status, w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("incorrect content type: %s", w.Header().Get("Content-Type"))
	}
	if !json.Valid(w.Body.Bytes()) {
		t.Fatalf("response is not valid JSON: %s", w.Body.String())
	}
	return w
}

func checkError(t *testing.T, w *httptest.ResponseRecorder, want string) {
	t.Helper()
	var response map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response) != 1 || response["error"] == "" {
		t.Fatalf("expected JSON error object, got %s", w.Body.String())
	}
	if want != "" && response["error"] != want {
		t.Fatalf("expected error %q, got %q", want, response["error"])
	}
}

func TestBudgets(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		h := newTestHandler(t)
		w := request(t, h, "GET", "/api/budgets", "", http.StatusOK)
		if strings.TrimSpace(w.Body.String()) != "[]" {
			t.Fatal("expected an empty budget array")
		}

		w = request(t, h, "POST", "/api/budgets", `{"category":"Food","limit":5000}`, http.StatusCreated)
		want := BudgetResponse{Category: "Food", Limit: 5000}
		var created BudgetResponse
		if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created != want {
			t.Fatalf("incorrect created budget: %s", w.Body.String())
		}

		w = request(t, h, "GET", "/api/budgets", "", http.StatusOK)
		var list []BudgetResponse
		if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || len(list) != 1 || list[0] != want {
			t.Fatalf("incorrect budget list: %s", w.Body.String())
		}

		request(t, h, "POST", "/api/budgets", `{"category":"Food","limit":6000}`, http.StatusCreated)
		w = request(t, h, "GET", "/api/budgets", "", http.StatusOK)
		if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || len(list) != 1 || list[0].Limit != 6000 {
			t.Fatalf("incorrect updated budget: %s", w.Body.String())
		}
	})

	cases := []struct {
		name string
		body string
	}{
		{"zero_limit", `{"category":"Food","limit":0}`},
		{"negative_limit", `{"category":"Food","limit":-1}`},
		{"empty_category", `{"category":"","limit":5000}`},
		{"bad_json", `{"limit":`},
		{"extra_json", `{"category":"Food","limit":5000} {}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newTestHandler(t)
			w := request(t, h, "POST", "/api/budgets", tc.body, http.StatusBadRequest)
			checkError(t, w, "")
			w = request(t, h, "GET", "/api/budgets", "", http.StatusOK)
			if strings.TrimSpace(w.Body.String()) != "[]" {
				t.Fatal("invalid budget was saved")
			}
		})
	}
}

func TestTransactions(t *testing.T) {
	const validTX = `{"amount":700,"category":"Food","description":"Lunch","date":"2026-12-22"}`

	t.Run("ok", func(t *testing.T) {
		h := newTestHandler(t)
		request(t, h, "POST", "/api/budgets", `{"category":"Food","limit":1000}`, http.StatusCreated)
		w := request(t, h, "GET", "/api/transactions", "", http.StatusOK)
		if strings.TrimSpace(w.Body.String()) != "[]" {
			t.Fatal("expected an empty transaction array")
		}

		w = request(t, h, "POST", "/api/transactions", validTX, http.StatusCreated)
		want := TransactionResponse{ID: 1, Amount: 700, Category: "Food", Description: "Lunch", Date: "2026-12-22"}
		var created TransactionResponse
		if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created != want {
			t.Fatalf("incorrect created transaction: %s", w.Body.String())
		}

		w = request(t, h, "GET", "/api/transactions", "", http.StatusOK)
		var list []TransactionResponse
		if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || len(list) != 1 || list[0] != want {
			t.Fatalf("incorrect transaction list: %s", w.Body.String())
		}
	})

	t.Run("exceeded", func(t *testing.T) {
		h := newTestHandler(t)
		request(t, h, "POST", "/api/budgets", `{"category":"Food","limit":1000}`, http.StatusCreated)
		request(t, h, "POST", "/api/transactions", validTX, http.StatusCreated)
		w := request(t, h, "POST", "/api/transactions", `{"amount":400,"category":"Food"}`, http.StatusConflict)
		checkError(t, w, "budget exceeded")

		w = request(t, h, "GET", "/api/transactions", "", http.StatusOK)
		var list []TransactionResponse
		if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || len(list) != 1 || list[0].Amount != 700 {
			t.Fatalf("rejected transaction changed the list: %s", w.Body.String())
		}
	})

	cases := []struct {
		name string
		body string
	}{
		{"bad_json", `{"amount":`},
		{"zero_amount", `{"amount":0,"category":"Food"}`},
		{"negative_amount", `{"amount":-10,"category":"Food"}`},
		{"empty_category", `{"amount":100,"category":""}`},
		{"unknown_field", `{"amount":100,"category":"Food","unexpected":true}`},
		{"extra_json", `{"amount":100,"category":"Food"} {}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newTestHandler(t)
			w := request(t, h, "POST", "/api/transactions", tc.body, http.StatusBadRequest)
			checkError(t, w, "")
			w = request(t, h, "GET", "/api/transactions", "", http.StatusOK)
			if strings.TrimSpace(w.Body.String()) != "[]" {
				t.Fatal("invalid transaction was saved")
			}
		})
	}
}

func TestRoutes(t *testing.T) {
	t.Run("ping", func(t *testing.T) {
		h := newTestHandler(t)
		w := request(t, h, "GET", "/ping", "", http.StatusOK)
		if strings.TrimSpace(w.Body.String()) != `"pong"` {
			t.Fatal("expected JSON pong")
		}
	})
	for _, path := range []string{"/ping", "/api/budgets", "/api/transactions"} {
		t.Run("method_not_allowed"+path, func(t *testing.T) {
			w := request(t, newTestHandler(t), "DELETE", path, "", http.StatusMethodNotAllowed)
			checkError(t, w, "method not allowed")
			if w.Header().Get("Allow") == "" {
				t.Fatal("expected Allow header")
			}
		})
	}
	t.Run("not_found", func(t *testing.T) {
		w := request(t, newTestHandler(t), "GET", "/api/unknown", "", http.StatusNotFound)
		checkError(t, w, "not found")
	})
}

// Подменяем хранилище, чтобы воспроизвести неожиданную внутреннюю ошибку.
type failingStore struct {
	service.Service
}

func (s failingStore) AddTransaction(context.Context, ledger.Transaction) (ledger.Transaction, error) {
	return ledger.Transaction{}, errors.New("storage unavailable")
}

func (s failingStore) SetBudget(context.Context, ledger.Budget) error {
	return errors.New("storage unavailable")
}

func TestInternalErrors(t *testing.T) {
	svc, closeFn := app.NewMemory()
	t.Cleanup(closeFn)
	h := NewHandler(failingStore{Service: svc})

	t.Run("transaction", func(t *testing.T) {
		w := request(t, h, "POST", "/api/transactions", `{"amount":100,"category":"Food"}`, http.StatusInternalServerError)
		checkError(t, w, "internal server error")
	})
	t.Run("budget", func(t *testing.T) {
		w := request(t, h, "POST", "/api/budgets", `{"category":"Food","limit":1000}`, http.StatusInternalServerError)
		checkError(t, w, "internal server error")
	})
}

func TestReportSummary(t *testing.T) {
	h := newTestHandler(t)
	request(t, h, "POST", "/api/transactions", `{"amount":700,"category":"Food","date":"2026-12-22"}`, http.StatusCreated)
	request(t, h, "POST", "/api/transactions", `{"amount":200,"category":"Food","date":"2026-12-21"}`, http.StatusCreated)
	request(t, h, "POST", "/api/transactions", `{"amount":100,"category":"Transport","date":"2026-12-22"}`, http.StatusCreated)
	request(t, h, "POST", "/api/transactions", `{"amount":999,"category":"Food","date":"2026-12-01"}`, http.StatusCreated)

	w := request(t, h, "GET", "/api/reports/summary?from=2026-12-20&to=2026-12-22", "", http.StatusOK)
	var report ledger.ReportSummary
	if err := json.Unmarshal(w.Body.Bytes(), &report); err != nil || report.Total != 1000 || len(report.Categories) != 2 || report.Categories[0].Amount != 900 {
		t.Fatalf("incorrect report: %s", w.Body.String())
	}

	w = request(t, h, "GET", "/api/reports/summary?from=bad&to=2026-12-22", "", http.StatusBadRequest)
	checkError(t, w, "from must be YYYY-MM-DD")
}
