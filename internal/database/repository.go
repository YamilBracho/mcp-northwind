package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"mcp-northwind/internal/domain"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

// ---------------------------------------------------------------------
//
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
//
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
