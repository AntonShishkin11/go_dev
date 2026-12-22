package api

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/AntonShishkin11/go_dev/gateway/internal/ledgerclient"
	pb "github.com/AntonShishkin11/go_dev/gateway/ledger/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"
)

type stubRPC struct {
	pb.UnimplementedLedgerServiceServer
}

func (stubRPC) AddTransaction(ctx context.Context, req *pb.CreateTransactionRequest) (*pb.Transaction, error) {
	switch req.GetCategory() {
	case "invalid":
		return nil, status.Error(codes.InvalidArgument, "invalid transaction")
	case "exceeded":
		return nil, status.Error(codes.FailedPrecondition, "budget exceeded")
	case "aborted":
		return nil, status.Error(codes.Aborted, "budget exceeded")
	case "timeout":
		return nil, status.Error(codes.DeadlineExceeded, "deadline exceeded")
	case "canceled":
		return nil, status.Error(codes.Canceled, "canceled")
	case "internal":
		return nil, status.Error(codes.Internal, "private error")
	}
	return &pb.Transaction{Id: 7, Amount: req.GetAmount(), Category: req.GetCategory(), Date: req.GetDate()}, nil
}

func (stubRPC) ListTransactions(context.Context, *emptypb.Empty) (*pb.ListTransactionsResponse, error) {
	return &pb.ListTransactionsResponse{}, nil
}

func (stubRPC) SetBudget(ctx context.Context, req *pb.CreateBudgetRequest) (*pb.Budget, error) {
	return &pb.Budget{Category: req.GetCategory(), Limit: req.GetLimit()}, nil
}

func (stubRPC) ListBudgets(context.Context, *emptypb.Empty) (*pb.ListBudgetsResponse, error) {
	return &pb.ListBudgetsResponse{Budgets: []*pb.Budget{{Category: "Food", Limit: 1000}}}, nil
}

func (stubRPC) GetReportSummary(ctx context.Context, req *pb.ReportSummaryRequest) (*pb.ReportSummaryResponse, error) {
	return &pb.ReportSummaryResponse{From: req.GetFrom(), To: req.GetTo(), Total: 700,
		Categories: []*pb.CategoryTotal{{Category: "Food", Amount: 700}}}, nil
}

func (stubRPC) ImportTransactions(ctx context.Context, req *pb.BulkImportRequest) (*pb.BulkImportResponse, error) {
	if req.GetWorkers() != 4 || len(req.GetTransactions()) != 2 {
		return nil, status.Error(codes.Internal, "unexpected request")
	}
	return &pb.BulkImportResponse{Accepted: 1, Rejected: 1,
		Errors: []*pb.BulkImportError{{Index: 1, Error: "budget exceeded"}}}, nil
}

func TestHTTPThroughGRPC(t *testing.T) {
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	pb.RegisterLedgerServiceServer(server, stubRPC{})
	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(server, healthServer)
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	go server.Serve(listener)
	t.Cleanup(func() { server.Stop(); listener.Close() })
	conn, err := grpc.NewClient("passthrough:///ledger", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	client := ledgerclient.New(conn)
	h := NewHandlerWithTimeout(client, 2*time.Second, client.Ready)
	request(t, h, "GET", "/ready", "", http.StatusOK)
	w := request(t, h, "POST", "/api/transactions", `{"amount":700,"category":"Food","date":"2026-12-22"}`, http.StatusCreated)
	var tx TransactionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &tx); err != nil || tx.ID != 7 || tx.Amount != 700 {
		t.Fatalf("unexpected transaction: %s", w.Body.String())
	}
	w = request(t, h, "GET", "/api/transactions", "", http.StatusOK)
	if w.Body.String() != "[]\n" {
		t.Fatalf("expected empty array, got %s", w.Body.String())
	}
	request(t, h, "POST", "/api/budgets", `{"category":"Food","limit":1000}`, http.StatusCreated)
	request(t, h, "GET", "/api/budgets", "", http.StatusOK)
	request(t, h, "GET", "/api/reports/summary?from=2026-12-01&to=2026-12-31", "", http.StatusOK)
	request(t, h, "POST", "/api/transactions/bulk?workers=4", `[{"amount":700,"category":"Food"},{"amount":400,"category":"Food"}]`, http.StatusOK)
	for _, tc := range []struct {
		category string
		code     int
		message  string
	}{
		{"invalid", 400, "invalid transaction"},
		{"exceeded", 409, "budget exceeded"},
		{"aborted", 409, "budget exceeded"},
		{"timeout", 504, "request timeout"},
		{"canceled", 504, "request timeout"},
		{"internal", 500, "internal server error"},
	} {
		t.Run(tc.category, func(t *testing.T) {
			body := `{"amount":100,"category":"` + tc.category + `"}`
			w := request(t, h, "POST", "/api/transactions", body, tc.code)
			checkError(t, w, tc.message)
		})
	}
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	w = request(t, h, "GET", "/ready", "", http.StatusServiceUnavailable)
	checkError(t, w, "ledger unavailable")
}
