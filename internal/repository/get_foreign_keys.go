package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"mcp-northwind/internal/domain"
)

// ---------------------------------------------------------------------
// returns a list of foreign keys for the specified table
// ---------------------------------------------------------------------
func (r *Repository) GetForeignKeys(
	ctx context.Context,
	tableName string,
) ([]domain.ForeignKeyInfo, error) {

	sqlQuery := buildGetForeignKeysSQL(tableName)
	result, err := executeGetForeignKeysSQL(ctx, r.DB, sqlQuery)
	if err != nil {
		return []domain.ForeignKeyInfo{}, err
	}

	return result, nil
}

// ---------------------------------------------------------------------
// Builds SQL
// ---------------------------------------------------------------------
func buildGetForeignKeysSQL(tableName string) string {
	return fmt.Sprintf(
		`PRAGMA foreign_key_list("%s")`,
		tableName,
	)
}

// ---------------------------------------------------------------------
// execute SQL
// ---------------------------------------------------------------------
func executeGetForeignKeysSQL(
	ctx context.Context,
	db *sql.DB,
	sqlQuery string,
) ([]domain.ForeignKeyInfo, error) {

	emptyList := []domain.ForeignKeyInfo{}

	rows, err := db.QueryContext(ctx, sqlQuery)
	if err != nil {
		log.Printf("[ERROR] GetForeignKeys: Error executing query: %v", err)
		return emptyList, err
	}
	defer rows.Close()

	var result []domain.ForeignKeyInfo
	for rows.Next() {
		var fk domain.ForeignKeyInfo
		if err := rows.Scan(&fk.ID, &fk.Sequence, &fk.Table, &fk.FromColumn, &fk.ToColumn, &fk.OnUpdate, &fk.OnDelete, &fk.Match); err != nil {
			log.Printf("[ERROR] GetForeignKeys: Error scanning rows: %v", err)
			return emptyList, err
		}
		result = append(result, fk)
	}

	if err := rows.Err(); err != nil {
		log.Printf("[ERROR] GetForeignKeys: Error after for rows.Next(): %v", err)
		return emptyList, err
	}

	return result, nil
}
