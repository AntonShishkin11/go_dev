package grpcapi

import (
	"context"
	"errors"
	"log"

	"github.com/AntonShishkin11/go_dev/ledger/domain"
	pb "github.com/AntonShishkin11/go_dev/ledger/ledger/v1"
	"github.com/AntonShishkin11/go_dev/ledger/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	pb.UnimplementedLedgerServiceServer
	service service.Service
}

func New(svc service.Service) *Server {
	return &Server{service: svc}
}

func createTransaction(req *pb.CreateTransactionRequest) domain.Transaction {
	return domain.Transaction{
		Amount: req.GetAmount(), Category: req.GetCategory(),
		Description: req.GetDescription(), Date: req.GetDate(),
	}
}

func transaction(tx domain.Transaction) *pb.Transaction {
	return &pb.Transaction{
		Id: int64(tx.ID), Amount: tx.Amount, Category: tx.Category,
		Description: tx.Description, Date: tx.Date,
	}
}

func budget(b domain.Budget) *pb.Budget {
	return &pb.Budget{Category: b.Category, Limit: b.Limit}
}

func (s *Server) AddTransaction(ctx context.Context, req *pb.CreateTransactionRequest) (*pb.Transaction, error) {
	created, err := s.service.AddTransaction(ctx, createTransaction(req))
	if err != nil {
		return nil, rpcError(err)
	}
	return transaction(created), nil
}

func (s *Server) ListTransactions(ctx context.Context, _ *emptypb.Empty) (*pb.ListTransactionsResponse, error) {
	items, err := s.service.ListTransactions(ctx)
	if err != nil {
		return nil, rpcError(err)
	}
	response := &pb.ListTransactionsResponse{}
	for _, item := range items {
		response.Transactions = append(response.Transactions, transaction(item))
	}
	return response, nil
}

func (s *Server) SetBudget(ctx context.Context, req *pb.CreateBudgetRequest) (*pb.Budget, error) {
	b := domain.Budget{Category: req.GetCategory(), Limit: req.GetLimit()}
	if err := s.service.SetBudget(ctx, b); err != nil {
		return nil, rpcError(err)
	}
	return budget(b), nil
}

func (s *Server) ListBudgets(ctx context.Context, _ *emptypb.Empty) (*pb.ListBudgetsResponse, error) {
	items, err := s.service.ListBudgets(ctx)
	if err != nil {
		return nil, rpcError(err)
	}
	response := &pb.ListBudgetsResponse{}
	for _, item := range items {
		response.Budgets = append(response.Budgets, budget(item))
	}
	return response, nil
}

func (s *Server) GetReportSummary(ctx context.Context, req *pb.ReportSummaryRequest) (*pb.ReportSummaryResponse, error) {
	report, err := s.service.GetReportSummary(ctx, req.GetFrom(), req.GetTo())
	if err != nil {
		return nil, rpcError(err)
	}
	response := &pb.ReportSummaryResponse{From: report.From, To: report.To, Total: report.Total}
	for _, item := range report.Categories {
		response.Categories = append(response.Categories, &pb.CategoryTotal{Category: item.Category, Amount: item.Amount})
	}
	return response, nil
}

func (s *Server) ImportTransactions(ctx context.Context, req *pb.BulkImportRequest) (*pb.BulkImportResponse, error) {
	workers := int(req.GetWorkers())
	if workers == 0 {
		workers = service.DefaultBulkWorkers
	}
	items := make([]domain.Transaction, 0, len(req.GetTransactions()))
	for _, item := range req.GetTransactions() {
		items = append(items, createTransaction(item))
	}

	summary, err := s.service.ImportTransactions(ctx, items, workers)
	if err != nil {
		log.Printf("Bulk import interrupted: accepted=%d rejected=%d: %v", summary.Accepted, summary.Rejected, err)
		return nil, rpcError(err)
	}
	response := &pb.BulkImportResponse{Accepted: summary.Accepted, Rejected: summary.Rejected}
	for _, item := range summary.Errors {
		response.Errors = append(response.Errors, &pb.BulkImportError{Index: int32(item.Index), Error: item.Error})
	}
	return response, nil
}

func rpcError(err error) error {
	var invalid *domain.ValidationError
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "request timeout")
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")
	case errors.As(err, &invalid):
		return status.Error(codes.InvalidArgument, invalid.Error())
	case errors.Is(err, domain.ErrBudgetExceeded):
		return status.Error(codes.FailedPrecondition, "budget exceeded")
	default:
		log.Println("Ledger service error:", err)
		return status.Error(codes.Internal, "internal server error")
	}
}
