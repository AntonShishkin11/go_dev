package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AntonShishkin11/go_dev/gateway/internal/api"
	"github.com/AntonShishkin11/go_dev/gateway/internal/ledgerclient"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func envDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func main() {
	if err := run(); err != nil {
		log.Fatal("Gateway error: ", err)
	}
}

func run() error {
	timeout, err := time.ParseDuration(envDefault("REQUEST_TIMEOUT", api.DefaultRequestTimeout.String()))
	if err != nil || timeout <= 0 {
		return errors.New("REQUEST_TIMEOUT must be a positive duration, for example 2s")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	addr := envDefault("LEDGER_ADDR", "localhost:50051")
	connectTimeout, err := time.ParseDuration(envDefault("LEDGER_CONNECT_TIMEOUT", "15s"))
	if err != nil || connectTimeout <= 0 {
		return errors.New("LEDGER_CONNECT_TIMEOUT must be a positive duration")
	}
	log.Printf("Connecting to Ledger at %s (timeout %s)", addr, connectTimeout)
	// Ledger находится в приватной Docker-сети; HTTP-прокси здесь не нужен.
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithNoProxy())
	if err != nil {
		return err
	}
	defer conn.Close()
	client := ledgerclient.New(conn)
	startup, cancel := context.WithTimeout(ctx, connectTimeout)
	err = client.Ready(startup)
	cancel()
	if err != nil {
		return fmt.Errorf("connect to Ledger at %s: %w", addr, err)
	}
	log.Printf("Connected to Ledger at %s", addr)
	port := envDefault("GATEWAY_PORT", "8080")
	server := &http.Server{
		Addr:              net.JoinHostPort("0.0.0.0", port),
		Handler:           api.NewHandlerWithTimeout(client, timeout, client.Ready),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("Request timeout:", timeout)
	log.Printf("Gateway service started on port %s", port)
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		log.Println("Gateway shutting down")
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return err
		}
		<-done
	}
	log.Println("Gateway stopped")
	return nil
}
