package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	ledger "github.com/AntonShishkin11/go_dev/ledger/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// LedgerClient описывает операции, необходимые HTTP-слою.
type LedgerClient interface {
	AddTransaction(context.Context, ledger.Transaction) (ledger.Transaction, error)
	ImportTransactions(context.Context, []ledger.Transaction, int) (ledger.BulkImportSummary, error)
	ListTransactions(context.Context) ([]ledger.Transaction, error)
	SetBudget(context.Context, ledger.Budget) error
	ListBudgets(context.Context) ([]ledger.Budget, error)
	GetReportSummary(context.Context, string, string) (ledger.ReportSummary, error)
}

const (
	defaultBulkWorkers = 4
	maxBulkWorkers     = 32
)

type handler struct {
	service LedgerClient
	ready   func(context.Context) error
}

func NewHandler(svc LedgerClient) http.Handler {
	return NewHandlerWithTimeout(svc, DefaultRequestTimeout)
}

func NewHandlerWithTimeout(svc LedgerClient, timeout time.Duration, readiness ...func(context.Context) error) http.Handler {
	h := &handler{service: svc}
	if len(readiness) > 0 {
		h.ready = readiness[0]
	}
	return loggingMiddleware(timeoutMiddleware(http.HandlerFunc(h.route), timeout))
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
	case "/ready":
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if h.ready != nil && h.ready(ctx) != nil {
			writeError(w, http.StatusServiceUnavailable, "ledger unavailable")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	case "/api/transactions/bulk":
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		h.importTransactions(w, r)
	case "/api/transactions":
		switch r.Method {
		case http.MethodGet:
			h.listTransactions(w, r)
		case http.MethodPost:
			h.createTransaction(w, r)
		default:
			w.Header().Set("Allow", "GET, POST")
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	case "/api/budgets":
		switch r.Method {
		case http.MethodGet:
			h.listBudgets(w, r)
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

	created, err := h.service.AddTransaction(r.Context(), tx)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, transactionResponse(created))
}

func (h *handler) importTransactions(w http.ResponseWriter, r *http.Request) {
	workers := defaultBulkWorkers
	if values, exists := r.URL.Query()["workers"]; exists {
		if len(values) != 1 {
			writeError(w, http.StatusBadRequest, "workers must be specified once")
			return
		}
		n, err := strconv.Atoi(values[0])
		if err != nil || n < 1 || n > maxBulkWorkers {
			writeError(w, http.StatusBadRequest, "workers must be between 1 and "+strconv.Itoa(maxBulkWorkers))
			return
		}
		workers = n
	}

	var requests []CreateTransactionRequest
	if err := readJSON(r, &requests); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if requests == nil {
		writeError(w, http.StatusBadRequest, "expected a JSON array")
		return
	}

	transactions := make([]ledger.Transaction, 0, len(requests))
	for _, request := range requests {
		transactions = append(transactions, request.toDomain())
	}
	summary, err := h.service.ImportTransactions(r.Context(), transactions, workers)
	if err != nil {
		log.Printf("Bulk import interrupted: accepted=%d rejected=%d: %v", summary.Accepted, summary.Rejected, err)
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (h *handler) listTransactions(w http.ResponseWriter, r *http.Request) {
	transactions, err := h.service.ListTransactions(r.Context())
	if err != nil {
		writeServiceError(w, err)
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

	if err := h.service.SetBudget(r.Context(), b); err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, budgetResponse(b))
}

func (h *handler) listBudgets(w http.ResponseWriter, r *http.Request) {
	budgets, err := h.service.ListBudgets(r.Context())
	if err != nil {
		writeServiceError(w, err)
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

	report, err := h.service.GetReportSummary(r.Context(), from, to)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func writeServiceError(w http.ResponseWriter, err error) {
	if rpc, ok := status.FromError(err); ok {
		switch rpc.Code() {
		case codes.InvalidArgument:
			writeError(w, http.StatusBadRequest, rpc.Message())
		case codes.FailedPrecondition, codes.Aborted:
			writeError(w, http.StatusConflict, "budget exceeded")
		case codes.DeadlineExceeded, codes.Canceled:
			writeError(w, http.StatusGatewayTimeout, "request timeout")
		default:
			log.Println("Ledger RPC error:", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	// Сохраняем обработку доменных ошибок для тестовых адаптеров в памяти.
	var invalid *ledger.ValidationError
	switch {
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		writeError(w, http.StatusGatewayTimeout, "request timeout")
	case errors.As(err, &invalid):
		writeError(w, http.StatusBadRequest, invalid.Error())
	case errors.Is(err, ledger.ErrBudgetExceeded):
		writeError(w, http.StatusConflict, "budget exceeded")
	default:
		log.Println("Service error:", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func readJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("expected exactly one JSON value")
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
