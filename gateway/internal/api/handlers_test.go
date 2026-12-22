package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ledger "github.com/AntonShishkin11/go_dev/ledger/core"
)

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

func TestPing(t *testing.T) {
	h := NewHandler(ledger.NewStore())
	w := request(t, h, "GET", "/ping", "", http.StatusOK)
	if strings.TrimSpace(w.Body.String()) != `"pong"` {
		t.Fatal("expected JSON pong")
	}
}

func TestAPI(t *testing.T) {
	h := NewHandler(ledger.NewStore())

	w := request(t, h, "GET", "/api/transactions", "", http.StatusOK)
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatal("expected an empty array")
	}
	w = request(t, h, "GET", "/api/budgets", "", http.StatusOK)
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatal("expected an empty budget array")
	}

	request(t, h, "POST", "/api/budgets", `{"category":"Food","limit":0}`, http.StatusBadRequest)
	request(t, h, "POST", "/api/budgets", `{"category":"Food","limit":5000}`, http.StatusCreated)
	request(t, h, "POST", "/api/budgets", `{"category":"Food","limit":1000}`, http.StatusCreated)

	w = request(t, h, "GET", "/api/budgets", "", http.StatusOK)
	var budgets []BudgetResponse
	if err := json.Unmarshal(w.Body.Bytes(), &budgets); err != nil || len(budgets) != 1 || budgets[0].Limit != 1000 {
		t.Fatalf("incorrect budgets: %s", w.Body.String())
	}

	request(t, h, "POST", "/api/transactions", `{"amount":-1,"category":"Food"}`, http.StatusBadRequest)
	request(t, h, "POST", "/api/transactions", `{"amount":`, http.StatusBadRequest)
	request(t, h, "POST", "/api/transactions", `{"amount":100,"category":""}`, http.StatusBadRequest)

	w = request(t, h, "POST", "/api/transactions", `{"amount":700,"category":"Food","description":"Lunch","date":"2026-12-22"}`, http.StatusCreated)
	var tx TransactionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &tx); err != nil || tx.ID != 1 || tx.Amount != 700 || tx.Description != "Lunch" {
		t.Fatalf("incorrect transaction: %s", w.Body.String())
	}

	w = request(t, h, "POST", "/api/transactions", `{"amount":400,"category":"Food"}`, http.StatusConflict)
	var problem map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &problem); err != nil || problem["error"] != "budget exceeded" {
		t.Fatalf("incorrect error response: %s", w.Body.String())
	}

	w = request(t, h, "GET", "/api/transactions", "", http.StatusOK)
	var list []TransactionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || len(list) != 1 || list[0].ID != 1 {
		t.Fatalf("incorrect transaction list: %s", w.Body.String())
	}

	request(t, h, "DELETE", "/api/transactions", "", http.StatusMethodNotAllowed)
	request(t, h, "GET", "/api/unknown", "", http.StatusNotFound)
}
