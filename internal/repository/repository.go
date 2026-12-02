// ---------------------------------------------------------------------
// repository.go
// Handles database operations
// Use dependency injection to pass the database connection to the
//
// Yamil Bracho
// 2026-Dic-01
// ---------------------------------------------------------------------

package repository

import (
	"database/sql"
)

// ---------------------------------------------------------------------
// Repository struct to hold the database connection
// ---------------------------------------------------------------------
type Repository struct {
	DB *sql.DB
}

// ---------------------------------------------------------------------
// NewRepository creates a new Repository instance with the provided
// database connection
// ---------------------------------------------------------------------
func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

