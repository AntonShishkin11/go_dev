package grpcapi

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/AntonShishkin11/go_dev/ledger/app"
	pb "github.com/AntonShishkin11/go_dev/ledger/ledger/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestLedgerRPC(t *testing.T) {
	svc, cleanup := app.NewMemory()
	t.Cleanup(cleanup)
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	pb.RegisterLedgerServiceServer(server, New(svc))
	go server.Serve(listener)
	t.Cleanup(func() { server.Stop(); listener.Close() })
	conn, err := grpc.NewClient("passthrough:///ledger", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	client := pb.NewLedgerServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := client.SetBudget(ctx, &pb.CreateBudgetRequest{Category: "Food", Limit: 1000}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.SetBudget(ctx, &pb.CreateBudgetRequest{Category: "Food", Limit: -1}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %v", err)
	}
	budgets, err := client.ListBudgets(ctx, &emptypb.Empty{})
	if err != nil || len(budgets.GetBudgets()) != 1 {
		t.Fatalf("unexpected budgets: %v, %v", budgets, err)
	}
	created, err := client.AddTransaction(ctx, &pb.CreateTransactionRequest{Category: "Food", Amount: 700, Date: "2026-12-22"})
	if err != nil || created.GetId() != 1 {
		t.Fatalf("unexpected transaction: %v, %v", created, err)
	}
	if _, err := client.AddTransaction(ctx, &pb.CreateTransactionRequest{Category: "Food", Amount: 400}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("expected FailedPrecondition, got %v", err)
	}
	bulk, err := client.ImportTransactions(ctx, &pb.BulkImportRequest{Workers: 4, Transactions: []*pb.CreateTransactionRequest{
		{Category: "Food", Amount: 100, Date: "2026-12-22"},
		{Category: "Food", Amount: -10},
		{Category: "Food", Amount: 500},
	}})
	if err != nil || bulk.GetAccepted() != 1 || bulk.GetRejected() != 2 || len(bulk.GetErrors()) != 2 {
		t.Fatalf("unexpected import: %v, %v", bulk, err)
	}
	transactions, err := client.ListTransactions(ctx, &emptypb.Empty{})
	if err != nil || len(transactions.GetTransactions()) != 2 {
		t.Fatalf("unexpected transactions: %v, %v", transactions, err)
	}
	report, err := client.GetReportSummary(ctx, &pb.ReportSummaryRequest{From: "2026-12-01", To: "2026-12-31"})
	if err != nil || report.GetTotal() != 800 || len(report.GetCategories()) != 1 {
		t.Fatalf("unexpected report: %v, %v", report, err)
	}
	if _, err := client.GetReportSummary(ctx, &pb.ReportSummaryRequest{From: "bad", To: "2026-12-31"}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %v", err)
	}
}
