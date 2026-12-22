package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/AntonShishkin11/go_dev/ledger/internal/cache"
	"github.com/AntonShishkin11/go_dev/ledger/internal/repository/pg"
	"github.com/AntonShishkin11/go_dev/ledger/internal/repository/memory"
	"github.com/AntonShishkin11/go_dev/ledger/service"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
)

func envDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func databaseURL() string {
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		return dsn
	}

	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(envDefault("DB_USER", "postgres"), envDefault("DB_PASS", "postgres")),
		Host:     net.JoinHostPort(envDefault("DB_HOST", "localhost"), envDefault("DB_PORT", "55432")),
		Path:     "/" + envDefault("DB_NAME", "cashapp"),
		RawQuery: "sslmode=disable",
	}
	return u.String()
}

func New(ctx context.Context) (service.Service, func(), error) {
	delay, err := time.ParseDuration(envDefault("REPORT_TEST_DELAY", "0s"))
	if err != nil || delay < 0 {
		return nil, nil, errors.New("REPORT_TEST_DELAY must be a non-negative duration")
	}
	db, err := sql.Open("pgx", databaseURL())
	if err != nil {
		return nil, nil, fmt.Errorf("open PostgreSQL: %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	log.Println("PostgreSQL connected")

	redisDB, err := strconv.Atoi(envDefault("REDIS_DB", "0"))
	if err != nil || redisDB < 0 {
		db.Close()
		return nil, nil, errors.New("REDIS_DB must be a non-negative integer")
	}
	client := redis.NewClient(&redis.Options{
		Addr:                  envDefault("REDIS_ADDR", "localhost:6379"),
		Password:              os.Getenv("REDIS_PASSWORD"),
		DB:                    redisDB,
		ContextTimeoutEnabled: true,
	})
	if err := client.Ping(pingCtx).Err(); err != nil {
		client.Close()
		db.Close()
		return nil, nil, fmt.Errorf("connect to Redis: %w", err)
	}
	log.Println("Redis connected")

	svc := service.New(pg.NewBudgets(db), pg.NewExpenses(db), pg.NewTransactions(db), cache.New(client), service.WithReportTestDelay(delay))
	closeFn := func() {
		if err := errors.Join(client.Close(), db.Close()); err != nil {
			log.Println("Close resources:", err)
		}
	}
	return svc, closeFn, nil
}

// NewMemory используется тестами Gateway вместо подключения к БД.
func NewMemory() (service.Service, func()) {
	repo := memory.New()
	return service.New(repo, repo, repo, nil), repo.Reset
}
