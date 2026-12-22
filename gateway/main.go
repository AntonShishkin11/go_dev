package main

import (
	"context"
	"errors"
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
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()
	client := ledgerclient.New(conn)
	startup, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = client.Ready(startup)
	cancel()
	if err != nil {
		return err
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
