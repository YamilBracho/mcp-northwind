package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"mcp-northwind/internal/domain"
)

// ---------------------------------------------------------------------
// returns a list of all tables and views in the database, excluding
// system tables.
// ---------------------------------------------------------------------
func (r *Repository) GetTablesAndViews() ([]domain.DbObject, error) {

	sqlQuery := buildGetTablesAndViewsSQL()
	result, err := executeGetTablesAndViewsSQL(context.Background(), r.DB, sqlQuery)
	if err != nil {
		log.Printf("%v", err)

		return nil, err
	}

	return result, nil
}

// ---------------------------------------------------------------------
// Builds SQL statement
// ---------------------------------------------------------------------
func buildGetTablesAndViewsSQL() string {
	return `
		SELECT name, type  
		FROM sqlite_master 
		WHERE type IN ('table', 'view') 
		AND name NOT LIKE 'sqlite_%'
		ORDER BY type, name
	`
}

// ---------------------------------------------------------------------
// Execute SQL Statement
// ---------------------------------------------------------------------
func executeGetTablesAndViewsSQL(ctx context.Context, db *sql.DB, sqlQuery string) ([]domain.DbObject, error) {

	emptyList := []domain.DbObject{}
	rows, err := db.QueryContext(ctx, sqlQuery)
	if err != nil {
		return nil, fmt.Errorf("[ERROR] GetTablesAndViewsS: failed to query tables (%s): %w", sqlQuery, err)
	}
	defer rows.Close()

	var result[]domain.DbObject
	for rows.Next() {
		var obj domain.DbObject
		if err := rows.Scan(&obj.Name, &obj.Type); err != nil {
			return emptyList, fmt.Errorf("[ERROR] GetTablesAndViews: failed to scan tables: %w", err)
		}
		result = append(result, obj)
	}

	if err := rows.Err(); err != nil {
		return emptyList, fmt.Errorf("[ERROR] GetTablesAndViews: failed to scan table name: %w", err)
	}

	return result, nil
}
