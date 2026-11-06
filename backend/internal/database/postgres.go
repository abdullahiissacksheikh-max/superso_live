package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	// pgx/v5 stdlib adapter registers the "pgx" driver name for database/sql.
	// It has correct SCRAM-SHA-256 support required by Neon PostgreSQL,
	// unlike lib/pq which mishandles Neon's iteration count of i=1.
	_ "github.com/jackc/pgx/v5/stdlib"
)

// DB wraps sql.DB to provide a consistent type throughout the application.
type DB struct {
	*sql.DB
}

// Connect opens and validates a PostgreSQL connection using the provided DATABASE_URL.
func Connect(databaseURL string) (*DB, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Connection pool settings tuned for a moderate-traffic SaaS backend.
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("failed to reach database (ping): %w", err)
	}

	return &DB{db}, nil
}
