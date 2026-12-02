// ---------------------------------------------------------------------
// database.go
// Handles database connection  
//
// Yamil Bracho
// 2026-Dic-01
// ---------------------------------------------------------------------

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

	// Read-only mode DSN (mode=ro)
	dsn := fmt.Sprintf("file:%s?mode=ro", dbPath)

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("[Error] Open sqlite database: %w", err)
	}

	// SQLite metadata workload.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	// Verifies sqlite file exists and is accessible, and that the connection is valid.
	if err := db.PingContext(ctx); err != nil {
		db.Close()

		return nil, fmt.Errorf("[Error] Ping sqlite database: %w", err)
	}

	return db, nil
}
