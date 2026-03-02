package main

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"

	"auth-module/pkg/config"

	"github.com/golang-migrate/migrate/v4"
	pgxv5 "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()

	ctx := context.Background()
	log.Println("Starting database migration process")

	connectionString := os.Getenv("DATABASE_URL")
	if strings.TrimSpace(connectionString) == "" {
		connectionString = cfg.DatabaseURL
	}
	if strings.TrimSpace(connectionString) == "" {
		log.Fatal("DATABASE_URL is empty (or DB_* variables are not set)")
	}

	dbConfig, err := pgxpool.ParseConfig(connectionString)
	if err != nil {
		log.Fatalf("Failed to parse database config: %v", err)
	}
	dbConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	pool, err := pgxpool.NewWithConfig(ctx, dbConfig)
	if err != nil {
		log.Fatalf("Failed to create database connection pool: %v", err)
	}
	defer pool.Close()

	log.Println("Database connection established successfully")

	if err := applyInitSQL(ctx, pool, "init.sql"); err != nil {
		log.Fatalf("Failed to apply init.sql: %v", err)
	}

	cmd := "up"
	if len(os.Args) > 1 {
		cmd = os.Args[len(os.Args)-1]
	}
	if cmd != "up" && cmd != "down" {
		log.Fatalf("Unknown command: %s (expected up|down)", cmd)
	}

	migrationsPath := filepath.FromSlash("cmd/migration/migrations")
	if _, err := os.Stat(migrationsPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Printf("No migrations directory found at %s; init.sql applied, nothing else to do", migrationsPath)
			return
		}
		log.Fatalf("Failed to stat migrations directory: %v", err)
	}

	db := stdlib.OpenDBFromPool(pool)
	defer func() { _ = db.Close() }()
	_ = db.PingContext(ctx)

	driver, err := pgxv5.WithInstance(db, &pgxv5.Config{})
	if err != nil {
		log.Fatalf("Failed to create migration driver: %v", err)
	}
	defer func() { _ = driver.Close() }()

	m, err := migrate.NewWithDatabaseInstance(
		"file://"+filepath.ToSlash(migrationsPath),
		"pgx",
		driver,
	)
	if err != nil {
		log.Fatalf("Failed to create migrate instance: %v", err)
	}
	defer func() { _, _ = m.Close() }()

	if cmd == "up" {
		if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			log.Fatalf("Migration up failed: %v", err)
		}
		log.Println("Migration up completed successfully")
	}

	if cmd == "down" {
		if err := m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			log.Fatalf("Migration down failed: %v", err)
		}
		log.Println("Migration down completed successfully")
	}
}

func applyInitSQL(ctx context.Context, pool *pgxpool.Pool, initPath string) error {
	sqlBytes, err := os.ReadFile(initPath)
	if err != nil {
		return err
	}

	query := strings.TrimSpace(string(sqlBytes))
	if query == "" {
		return nil
	}

	_, err = pool.Exec(ctx, query)
	return err
}
