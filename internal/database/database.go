package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func Init(databaseURL string) error {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return fmt.Errorf("invalid database url: %w", err)
	}

	config.MaxConns = 20
	config.MinConns = 5
	config.MaxConnLifetime = 5 * time.Hour
	config.HealthCheckPeriod = 30 * time.Second

	Pool, err = pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return fmt.Errorf("failed to create connection pool: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := Pool.Ping(ctx); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("PostgreSQL connected successfully!")
	log.Printf("Pool: Max=%d, Min=%d", config.MaxConns, config.MinConns)
	return nil
}

func Close() {
	if Pool != nil {
		Pool.Close()
		log.Println("PostgreSQL connection pool closed")
	}
}

func HealthCheck(ctx context.Context) error {
	return Pool.Ping(ctx)
}

func Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	return Pool.Exec(ctx, query, args...)
}

func QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	return Pool.QueryRow(ctx, query, args...)
}

func Query(ctx context.Context, query string, args ...any) (pgx.Rows, error) {
	return Pool.Query(ctx, query, args...)
}
