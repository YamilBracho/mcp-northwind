// ---------------------------------------------------------------------
// repository.go
// Handles database operations
// Use dependency injection to pass the database connection to the 
//
// Yamil Bracho
// 2026-Dic-01
// ---------------------------------------------------------------------

package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"mcp-northwind/internal/domain"
	"strings"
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

// ---------------------------------------------------------------------
// returns a list of all tables and views in the database, excluding 
// system tables.
// ---------------------------------------------------------------------
func (r *Repository) GetTablesAndViews(ctx context.Context) ([]domain.DbObject, error) {
	emptyList := []domain.DbObject{}

	query := `
		SELECT name, type  
		FROM sqlite_master 
		WHERE type IN ('table', 'view') 
		AND name NOT LIKE 'sqlite_%'
		ORDER BY type, name
	`
	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		log.Printf("[ERROR] GetTablesAndViews: Error executing query: %v", err)
		return emptyList, err
	}
	defer rows.Close()

	var list []domain.DbObject
	for rows.Next() {
		var obj domain.DbObject
		if err := rows.Scan(&obj.Name, &obj.Type); err != nil {
			log.Printf("[ERROR] GetTablesAndViews: Error scanning rows: %v", err)
			return emptyList, err
		}
		list = append(list, obj)
	}

	if err := rows.Err(); err != nil {
		log.Printf("[ERROR] GetTablesAndViews: Error after for rows.Next(): %v", err)
		return emptyList, err
	}

	return list, nil
}

// ---------------------------------------------------------------------
// returns a list of foreign keys for the specified table
// ---------------------------------------------------------------------
func (r *Repository) GetForeignKeys(ctx context.Context, tableName string) ([]domain.ForeignKeyInfo, error) {
	emptyList := []domain.ForeignKeyInfo{}
	query := fmt.Sprintf(
		`PRAGMA foreign_key_list("%s")`,
		tableName,
	)

	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		log.Printf("[ERROR] GetForeignKeys: Error executing query: %v", err)
		return emptyList, err
	}
	defer rows.Close()

	var foreignKeys []domain.ForeignKeyInfo
	for rows.Next() {
		var fk domain.ForeignKeyInfo
		if err := rows.Scan(&fk.ID, &fk.Sequence, &fk.Table, &fk.FromColumn, &fk.ToColumn, &fk.OnUpdate, &fk.OnDelete, &fk.Match); err != nil {
			log.Printf("[ERROR] GetForeignKeys: Error scanning rows: %v", err)
			return emptyList, err
		}
		foreignKeys = append(foreignKeys, fk)
	}
	if err := rows.Err(); err != nil {
		log.Printf("[ERROR] GetForeignKeys: Error after for rows.Next(): %v", err)
		return emptyList, err
	}

	return foreignKeys, nil
}

// ---------------------------------------------------------------------
// returns a list of all tables in the database, excluding system tables 
// and the specified table to exclude.
// ---------------------------------------------------------------------
func (r *Repository) GetTablesExceptOne(ctx context.Context, excludeTable string) ([]string, error) {

	emptyList := []string{}
	query := `
	  SELECT name 
	  FROM sqlite_master 
	  WHERE type = 'table' 
	  AND name NOT LIKE 'sqlite_%'
	  AND name != ?
	`
	rows, err := r.DB.QueryContext(ctx, query, excludeTable)
	if err != nil {
		log.Printf("[ERROR] GetTablesExceptOne: Error executing query: %v", err)
		return emptyList, err
	}
	defer rows.Close()

	var list []string
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			log.Printf("[ERROR] GetTablesExceptOne: Error scanning rows: %v", err)
			return emptyList, err
		}
		list = append(list, tableName)
	}

	if err := rows.Err(); err != nil {
		log.Printf("[ERROR] GetTablesExceptOne: Error after for rows.Next(): %v", err)
		return emptyList, err
	}

	return list, nil
}

// ---------------------------------------------------------------------
// executes SQL SELECT or WITH query and returns the result
// Returns a slice of maps, where each map represents a row with column 
// names as keys and their corresponding values.
// ---------------------------------------------------------------------
func (r *Repository) ExecuteReadOnlySQL(ctx context.Context, sqlQuery string, limit int) ([]map[string]any, error) {

	// Adjust limit to be within the allowed range
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	cleanSQL := strings.TrimSuffix(strings.TrimSpace(sqlQuery), ";")
	wrapped := fmt.Sprintf("SELECT * FROM (%s) AS q LIMIT ?", cleanSQL)

	rows, err := r.DB.QueryContext(ctx, wrapped, limit)
	if err != nil {
		log.Printf("[ERROR] ExecuteReadOnlySQL: Error executing SQL query(%s): %v", wrapped, err)
		return nil, err
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		log.Printf("[ERROR] ExecuteReadOnlySQL: Error getting columns: %v", err)
		return nil, err
	}

	var records []map[string]any
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))

		for i := range vals {
			ptrs[i] = &vals[i]
		}

		if err := rows.Scan(ptrs...); err != nil {
			log.Printf("[ERROR] ExecuteReadOnlySQL: Error scanning rows: %v", err)
			return nil, err
		}

		rowMap := make(map[string]any, len(cols))
		for i, col := range cols {
			if b, ok := vals[i].([]byte); ok {
				rowMap[col] = string(b)
			} else {
				rowMap[col] = vals[i]
			}
		}
		records = append(records, rowMap)
	}

	if err := rows.Err(); err != nil {
		log.Printf("[ERROR] ExecuteReadOnlySQL: Error after for rows.Next(): %v", err)
		return nil, err
	}

	return records, nil

}
