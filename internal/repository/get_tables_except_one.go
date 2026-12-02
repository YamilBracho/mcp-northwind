package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"
)

// ---------------------------------------------------------------------
// returns a list of all tables in the database, excluding system tables
// and the specified table to exclude.
// ---------------------------------------------------------------------
func (r *Repository) GetTablesExceptOne(
	ctx context.Context,
	excludeTable string,
) ([]string, error) {

	sqlQuery := buildGetTablesExceptOneSQL()
	result, err := executeGetTablesExceptOneSQL(ctx, r.DB, sqlQuery, excludeTable)
	if err != nil {
		log.Printf("[ERROR] GetTablesExceptOne: %v", err)
		return []string{}, fmt.Errorf("[ERROR] GetTablesExceptOne: %w", err)
	}

	return result, nil
}

// ---------------------------------------------------------------------
// Builds SQL statement
// ---------------------------------------------------------------------
func buildGetTablesExceptOneSQL() string {
	return `
	  SELECT name 
	  FROM sqlite_master 
	  WHERE type = 'table' 
	  AND name NOT LIKE 'sqlite_%'
	  AND name != ?
	`
}

// ---------------------------------------------------------------------
// Execute SQL Statement
// ---------------------------------------------------------------------
func executeGetTablesExceptOneSQL(
	ctx context.Context,
	db *sql.DB,
	sqlQuery string,
	excludeTable string,
) ([]string, error) {

	emptyList := []string{}
	rows, err := db.QueryContext(ctx, sqlQuery, excludeTable)
	if err != nil {
		return emptyList, fmt.Errorf("[ERROR] GetTablesExceptOne: failed to execute query: %w", err)
	}
	defer rows.Close()

	var list []string
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			return emptyList, err
		}
		list = append(list, tableName)
	}

	if err := rows.Err(); err != nil {
		return emptyList, err
	}

	return list, nil

}
