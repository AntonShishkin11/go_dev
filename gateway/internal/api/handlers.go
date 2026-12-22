package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	ledger "github.com/AntonShishkin11/go_dev/ledger/core"
)

type ledgerStore interface {
	AddTransaction(ledger.Transaction) (ledger.Transaction, error)
	ListTransactions() ([]ledger.Transaction, error)
	SetBudget(ledger.Budget) error
	ListBudgets() ([]ledger.Budget, error)
	GetReportSummary(context.Context, string, string) (ledger.ReportSummary, error)
}

type handler struct {
	store ledgerStore
}

func NewHandler(store ledgerStore) http.Handler {
	h := &handler{store: store}
	return loggingMiddleware(http.HandlerFunc(h.route))
}

func (h *handler) route(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/ping":
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		writeJSON(w, http.StatusOK, "pong")
	case "/api/transactions":
		switch r.Method {
		case http.MethodGet:
			h.listTransactions(w)
		case http.MethodPost:
			h.createTransaction(w, r)
		default:
			w.Header().Set("Allow", "GET, POST")
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	case "/api/budgets":
		switch r.Method {
		case http.MethodGet:
			h.listBudgets(w)
		case http.MethodPost:
			h.createBudget(w, r)
		default:
			w.Header().Set("Allow", "GET, POST")
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	case "/api/reports/summary":
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		h.reportSummary(w, r)
	default:
		writeError(w, http.StatusNotFound, "not found")
	}
}

func (h *handler) createTransaction(w http.ResponseWriter, r *http.Request) {
	var request CreateTransactionRequest
	if err := readJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	tx := request.toDomain()
	if err := tx.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	created, err := h.store.AddTransaction(tx)
	if errors.Is(err, ledger.ErrBudgetExceeded) {
		writeError(w, http.StatusConflict, "budget exceeded")
		return
	}
	if err != nil {
		log.Println("Cannot create transaction:", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusCreated, transactionResponse(created))
}

func (h *handler) listTransactions(w http.ResponseWriter) {
	transactions, err := h.store.ListTransactions()
	if err != nil {
		log.Println("Cannot list transactions:", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	result := make([]TransactionResponse, 0, len(transactions))
	for _, tx := range transactions {
		result = append(result, transactionResponse(tx))
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *handler) createBudget(w http.ResponseWriter, r *http.Request) {
	var request CreateBudgetRequest
	if err := readJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	b := request.toDomain()
	if err := b.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.store.SetBudget(b); err != nil {
		log.Println("Cannot set budget:", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusCreated, budgetResponse(b))
}

func (h *handler) listBudgets(w http.ResponseWriter) {
	budgets, err := h.store.ListBudgets()
	if err != nil {
		log.Println("Cannot list budgets:", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	result := make([]BudgetResponse, 0, len(budgets))
	for _, b := range budgets {
		result = append(result, budgetResponse(b))
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *handler) reportSummary(w http.ResponseWriter, r *http.Request) {
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if err := ledger.ValidateReportPeriod(from, to); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	report, err := h.store.GetReportSummary(r.Context(), from, to)
	if err != nil {
		log.Println("Cannot create report:", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func readJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("expected exactly one JSON object")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Println("Cannot write JSON response:", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
