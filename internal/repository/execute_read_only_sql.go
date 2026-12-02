package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
)

// ---------------------------------------------------------------------
// executes SQL SELECT or WITH query and returns the result
// Returns a slice of maps, where each map represents a row with column
// names as keys and their corresponding values.
// ---------------------------------------------------------------------
func (r *Repository) ExecuteReadOnlySQL(
	ctx context.Context,
	sqlQuery string,
	limit int,
) ([]map[string]any, error) {

	limit, cleanSQL := normalizeExecuteReadOnlySQLInput(limit, sqlQuery)
	wrapped := buildSQL(cleanSQL)

	result, err := executeSQL(ctx, r.DB, wrapped, limit)
	if err != nil {
		log.Printf("[ERROR] ExecuteReadOnlySQL: %v", err)
		return nil, err
	}

	return result, nil

}

// ---------------------------------------------------------------------
// Validates and make suitable input
// ---------------------------------------------------------------------
func normalizeExecuteReadOnlySQLInput(
	limit int,
	sqlQuery string,
) (int, string) {

	// Adjust limit to be within the allowed range
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	cleanSQL := strings.TrimSuffix(strings.TrimSpace(sqlQuery), ";")

	return limit, cleanSQL

}

// ---------------------------------------------------------------------
// Builds SQL statement
// ---------------------------------------------------------------------
func buildSQL(cleanSQL string) string {
	return fmt.Sprintf("SELECT * FROM (%s) AS q LIMIT ?", cleanSQL)
}

// ---------------------------------------------------------------------
// Execute SQL Statement
// ---------------------------------------------------------------------
func executeSQL(
	ctx context.Context,
	db *sql.DB,
	sqlQuery string,
	limit int,
) ([]map[string]any, error) {

	rows, err := db.QueryContext(ctx, sqlQuery, limit)
	if err != nil {
		err := fmt.Errorf("[ERROR] ExecuteReadOnlySQL: failed to execute query (%s): %v", sqlQuery, err)
		return nil, err
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		err := fmt.Errorf("[ERROR] ExecuteReadOnlySQL: Error getting columns: %v", err)
		return nil, err
	}

	var result []map[string]any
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
		result = append(result, rowMap)
	}

	if err := rows.Err(); err != nil {
		err := fmt.Errorf("[ERROR] ExecuteReadOnlySQL: Error after for rows.Next(): %v", err)
		return nil, err
	}

	return result, nil
}
