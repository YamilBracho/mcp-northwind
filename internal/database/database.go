package database

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
)

// ---------------------------------------------------------------------
// Open Database connection
// ---------------------------------------------------------------------
func GetConnection(ctx context.Context, dbName string) (*sql.DB, error) {

	dbPath := filepath.Join(".", dbName)

	// DSN en modo solo lectura (mode=ro)
	dsn := fmt.Sprintf("file:%s?mode=ro", dbPath)

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	// SQLite metadata workload.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	// Verifica que el archivo exista y sea legible
	if err := db.PingContext(ctx); err != nil {
		db.Close()

		return nil, fmt.Errorf("ping sqlite database: %w", err)
	}

	return db, nil
}
