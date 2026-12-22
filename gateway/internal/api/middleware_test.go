package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AntonShishkin11/go_dev/ledger/app"
	"github.com/AntonShishkin11/go_dev/ledger/domain"
	"github.com/AntonShishkin11/go_dev/ledger/service"
)

func TestTimeoutMiddleware(t *testing.T) {
	finished := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
		finished = true
		writeJSON(w, http.StatusOK, "late response")
	})
	h := timeoutMiddleware(next, 20*time.Millisecond)
	w := request(t, h, "GET", "/api/test", "", http.StatusGatewayTimeout)
	checkError(t, w, "request timeout")
	if !finished {
		t.Fatal("handler did not finish before response")
	}
}

type slowReportService struct {
	service.Service
	finished chan struct{}
}

func (s slowReportService) GetReportSummary(ctx context.Context, from, to string) (domain.ReportSummary, error) {
	defer close(s.finished)
	<-ctx.Done()
	return domain.ReportSummary{}, ctx.Err()
}

func TestReportTimeout(t *testing.T) {
	svc, closeFn := app.NewMemory()
	t.Cleanup(closeFn)
	finished := make(chan struct{})
	h := NewHandlerWithTimeout(slowReportService{Service: svc, finished: finished}, 20*time.Millisecond)
	w := request(t, h, "GET", "/api/reports/summary?from=2026-12-01&to=2026-12-31", "", http.StatusGatewayTimeout)
	checkError(t, w, "request timeout")
	select {
	case <-finished:
	default:
		t.Fatal("report did not finish after cancellation")
	}
}

func TestCanceledRequest(t *testing.T) {
	h := newTestHandler(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := httptest.NewRequest(http.MethodGet, "/api/budgets", nil).WithContext(ctx)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusGatewayTimeout {
		t.Fatalf("expected 504, got %d", w.Code)
	}
	checkError(t, w, "request timeout")
}
