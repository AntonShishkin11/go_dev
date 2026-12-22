package ledger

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

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
)

type PostgresStore struct {
	db    *sql.DB
	cache *redis.Client
}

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

func OpenPostgresStore() (*PostgresStore, error) {
	db, err := sql.Open("pgx", databaseURL())
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	log.Println("PostgreSQL connected")

	redisDB, err := strconv.Atoi(envDefault("REDIS_DB", "0"))
	if err != nil || redisDB < 0 {
		db.Close()
		return nil, errors.New("REDIS_DB must be a non-negative integer")
	}

	cache := redis.NewClient(&redis.Options{
		Addr:     envDefault("REDIS_ADDR", "localhost:6379"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       redisDB,
	})
	if err := cache.Ping(ctx).Err(); err != nil {
		cache.Close()
		db.Close()
		return nil, fmt.Errorf("connect to Redis: %w", err)
	}
	log.Println("Redis connected")

	return &PostgresStore{db: db, cache: cache}, nil
}

func (s *PostgresStore) Close() error {
	return errors.Join(s.cache.Close(), s.db.Close())
}

func (s *PostgresStore) SetBudget(b Budget) error {
	if err := b.Validate(); err != nil {
		return err
	}

	_, err := s.db.Exec(`
		INSERT INTO budgets (category, limit_amount)
		VALUES ($1, $2::text::numeric)
		ON CONFLICT (category) DO UPDATE SET limit_amount = EXCLUDED.limit_amount`,
		b.Category, strconv.FormatFloat(b.Limit, 'f', 2, 64))
	return err
}

func (s *PostgresStore) ListBudgets() ([]Budget, error) {
	rows, err := s.db.Query("SELECT category, limit_amount FROM budgets ORDER BY category")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []Budget{}
	for rows.Next() {
		var b Budget
		if err := rows.Scan(&b.Category, &b.Limit); err != nil {
			return nil, err
		}
		result = append(result, b)
	}
	return result, rows.Err()
}

func (s *PostgresStore) AddTransaction(tx Transaction) (Transaction, error) {
	if err := tx.Validate(); err != nil {
		return Transaction{}, err
	}
	if tx.Date == "" {
		tx.Date = time.Now().Format("2006-01-02")
	}

	dbtx, err := s.db.Begin()
	if err != nil {
		return Transaction{}, err
	}
	defer dbtx.Rollback()

	amount := strconv.FormatFloat(tx.Amount, 'f', 2, 64)

	// Блокируем бюджет категории до завершения проверки и вставки.
	var limit string
	err = dbtx.QueryRow("SELECT limit_amount::text FROM budgets WHERE category=$1 FOR UPDATE", tx.Category).Scan(&limit)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Transaction{}, err
	}
	if err == nil {
		var exceeded bool
		err = dbtx.QueryRow(`
			SELECT COALESCE(SUM(amount), 0) + $2::text::numeric > $3::text::numeric
			FROM expenses WHERE category=$1`, tx.Category, amount, limit).Scan(&exceeded)
		if err != nil {
			return Transaction{}, err
		}
		if exceeded {
			return Transaction{}, ErrBudgetExceeded
		}
	}

	err = dbtx.QueryRow(`
		INSERT INTO expenses (amount, category, description, date)
		VALUES ($1::text::numeric, $2, $3, $4::text::date)
		RETURNING id, amount`, amount, tx.Category, tx.Description, tx.Date).Scan(&tx.ID, &tx.Amount)
	if err != nil {
		return Transaction{}, err
	}
	if err := dbtx.Commit(); err != nil {
		return Transaction{}, err
	}
	return tx, nil
}

func (s *PostgresStore) ListTransactions() ([]Transaction, error) {
	rows, err := s.db.Query(`
		SELECT id, amount, category, COALESCE(description, ''), date
		FROM expenses ORDER BY date DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []Transaction{}
	for rows.Next() {
		var tx Transaction
		var date time.Time
		if err := rows.Scan(&tx.ID, &tx.Amount, &tx.Category, &tx.Description, &date); err != nil {
			return nil, err
		}
		tx.Date = date.Format("2006-01-02")
		result = append(result, tx)
	}
	return result, rows.Err()
}
