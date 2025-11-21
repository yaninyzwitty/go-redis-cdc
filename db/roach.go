package db

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/yaninyzwitty/go-cdc-postgres/config"
	"github.com/yaninyzwitty/go-cdc-postgres/internal/repository"
)

func NewPool(cfg *config.Config) (*pgxpool.Pool, error) {
	// Load .env but do not fail if missing
	if err := godotenv.Load(); err != nil {
		slog.Error("failed to load from .env", "error", err)
	}
	connString := os.Getenv("DB_URL")
	if connString == "" {
		slog.Error("Connection url cant be empty")
	}
	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		return nil, fmt.Errorf("failed to create pool: %w", err)
	}

	// ping db
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return pool, nil

}

func NewQueries(pool *pgxpool.Pool) *repository.Queries {
	return repository.New(pool)
}
