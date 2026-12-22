package ledgerclient

import (
	"context"
	"errors"

	pb "github.com/AntonShishkin11/go_dev/gateway/ledger/v1"
	"github.com/AntonShishkin11/go_dev/ledger/domain"
	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/protobuf/types/known/emptypb"
)

// Client преобразует модели HTTP-слоя в запросы gRPC. Бизнес-логика выполняется в Ledger.
type Client struct {
	rpc    pb.LedgerServiceClient
	health healthpb.HealthClient
}

func New(conn grpc.ClientConnInterface) *Client {
	return &Client{
		rpc:    pb.NewLedgerServiceClient(conn),
		health: healthpb.NewHealthClient(conn),
	}
}

func (c *Client) Ready(ctx context.Context) error {
	response, err := c.health.Check(ctx, &healthpb.HealthCheckRequest{}, grpc.WaitForReady(true))
	if err != nil {
		return err
	}
	if response.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		return errors.New("Ledger is not ready")
	}
	return nil
}

func createTransaction(tx domain.Transaction) *pb.CreateTransactionRequest {
	return &pb.CreateTransactionRequest{
		Amount: tx.Amount, Category: tx.Category, Description: tx.Description, Date: tx.Date,
	}
}

func transaction(tx *pb.Transaction) domain.Transaction {
	return domain.Transaction{
		ID: int(tx.GetId()), Amount: tx.GetAmount(), Category: tx.GetCategory(),
		Description: tx.GetDescription(), Date: tx.GetDate(),
	}
}

func (c *Client) AddTransaction(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	response, err := c.rpc.AddTransaction(ctx, createTransaction(tx))
	if err != nil {
		return domain.Transaction{}, err
	}
	return transaction(response), nil
}

func (c *Client) ListTransactions(ctx context.Context) ([]domain.Transaction, error) {
	response, err := c.rpc.ListTransactions(ctx, &emptypb.Empty{})
	if err != nil {
		return nil, err
	}
	items := make([]domain.Transaction, 0, len(response.GetTransactions()))
	for _, item := range response.GetTransactions() {
		items = append(items, transaction(item))
	}
	return items, nil
}

func (c *Client) SetBudget(ctx context.Context, b domain.Budget) error {
	_, err := c.rpc.SetBudget(ctx, &pb.CreateBudgetRequest{Category: b.Category, Limit: b.Limit})
	return err
}

func (c *Client) ListBudgets(ctx context.Context) ([]domain.Budget, error) {
	response, err := c.rpc.ListBudgets(ctx, &emptypb.Empty{})
	if err != nil {
		return nil, err
	}
	items := make([]domain.Budget, 0, len(response.GetBudgets()))
	for _, b := range response.GetBudgets() {
		items = append(items, domain.Budget{Category: b.GetCategory(), Limit: b.GetLimit()})
	}
	return items, nil
}

func (c *Client) GetReportSummary(ctx context.Context, from, to string) (domain.ReportSummary, error) {
	response, err := c.rpc.GetReportSummary(ctx, &pb.ReportSummaryRequest{From: from, To: to})
	if err != nil {
		return domain.ReportSummary{}, err
	}
	result := domain.ReportSummary{
		From: response.GetFrom(), To: response.GetTo(), Total: response.GetTotal(),
		Categories: make([]domain.CategoryTotal, 0, len(response.GetCategories())),
	}
	for _, item := range response.GetCategories() {
		result.Categories = append(result.Categories, domain.CategoryTotal{Category: item.GetCategory(), Amount: item.GetAmount()})
	}
	return result, nil
}

func (c *Client) ImportTransactions(ctx context.Context, transactions []domain.Transaction, workers int) (domain.BulkImportSummary, error) {
	req := &pb.BulkImportRequest{Workers: int32(workers)}
	for _, item := range transactions {
		req.Transactions = append(req.Transactions, createTransaction(item))
	}
	response, err := c.rpc.ImportTransactions(ctx, req)
	if err != nil {
		return domain.BulkImportSummary{}, err
	}
	summary := domain.BulkImportSummary{
		Accepted: response.GetAccepted(), Rejected: response.GetRejected(),
		Errors: make([]domain.BulkImportError, 0, len(response.GetErrors())),
	}
	for _, item := range response.GetErrors() {
		summary.Errors = append(summary.Errors, domain.BulkImportError{Index: int(item.GetIndex()), Error: item.GetError()})
	}
	return summary, nil
}
