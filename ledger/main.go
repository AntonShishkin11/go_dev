package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AntonShishkin11/go_dev/ledger/app"
	"github.com/AntonShishkin11/go_dev/ledger/internal/grpcapi"
	pb "github.com/AntonShishkin11/go_dev/ledger/ledger/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	port := os.Getenv("LEDGER_PORT")
	if port == "" {
		port = "50051"
	}
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		if err := checkHealth(port); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := run(port); err != nil {
		log.Fatal("Ledger startup or server error: ", err)
	}
}

func checkHealth(port string) error {
	conn, err := grpc.NewClient(net.JoinHostPort("127.0.0.1", port), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	response, err := healthpb.NewHealthClient(conn).Check(ctx, &healthpb.HealthCheckRequest{})
	if err != nil {
		return err
	}
	if response.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		return errors.New("Ledger is not ready")
	}
	return nil
}

func run(port string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	svc, closeFn, err := app.New(ctx)
	if err != nil {
		return err
	}
	defer closeFn()

	// Не сообщаем о готовности до проверки схемы базы.
	startupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	budgets, err := svc.ListBudgets(startupCtx)
	if err != nil {
		return fmt.Errorf("read budgets (apply Goose migrations): %w", err)
	}
	transactions, err := svc.ListTransactions(startupCtx)
	if err != nil {
		return fmt.Errorf("read transactions (apply Goose migrations): %w", err)
	}
	log.Printf("Budgets in PostgreSQL: %d; transactions: %d", len(budgets), len(transactions))

	listener, err := net.Listen("tcp", net.JoinHostPort("0.0.0.0", port))
	if err != nil {
		return err
	}
	defer listener.Close()

	server := grpc.NewServer(grpc.UnaryInterceptor(logRequest))
	pb.RegisterLedgerServiceServer(server, grpcapi.New(svc))
	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(server, healthServer)
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthServer.SetServingStatus(pb.LedgerService_ServiceDesc.ServiceName, healthpb.HealthCheckResponse_SERVING)
	log.Printf("Ledger gRPC service listening on :%s", port)

	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			return err
		}
	case <-ctx.Done():
		healthServer.Shutdown()
		log.Println("Ledger shutting down")
		stopped := make(chan struct{})
		go func() {
			server.GracefulStop()
			close(stopped)
		}()
		timer := time.NewTimer(5 * time.Second)
		defer timer.Stop()
		select {
		case <-stopped:
		case <-timer.C:
			server.Stop()
			<-stopped
		}
		<-done
	}
	log.Println("Ledger stopped")
	return nil
}

func logRequest(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	start := time.Now()
	response, err := handler(ctx, req)
	if info.FullMethod != "/grpc.health.v1.Health/Check" {
		log.Printf("gRPC %s %s", info.FullMethod, time.Since(start))
	}
	return response, err
}
