// ---------------------------------------------------------------------
// Tool Handlers
//
// Define MCP Tool Handlers for the Northwind database.
// These handlers provide functionality to list database objects,
// describe table relations, and execute read-only SQL queries.
//
// repository is injected into the handlers to allow for database
// operations.
//
// Yamil Bracho
// 2026-Dic-01
// ---------------------------------------------------------------------

package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mcp-northwind/internal/database"
	"mcp-northwind/internal/utils"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type TableInput struct {
	Table string `json:"table" jsonschema:"Exact table name, for example Customers or Orders"`
}

type QueryInput struct {
	SQL   string `json:"sql" jsonschema:"Read-only SELECT or WITH SQL query"`
	Limit int    `json:"limit,omitempty" jsonschema:"Maximum rows to return (default 50, max 200)"`
}

type Handler struct {
	repository *database.Repository
}

// ---------------------------------------------------------------------
// Creates new Handler instance with the provided repository
// ---------------------------------------------------------------------
func NewHandler(repository *database.Repository) *Handler {
	return &Handler{
		repository: repository,
	}
}

// ---------------------------------------------------------------------
// Returns list of tables and Views
// ---------------------------------------------------------------------
func (h *Handler) ListObjectsDBToolHandler(
	ctx context.Context,
	 _ *mcp.CallToolRequest,
	  _ any,
) (*mcp.CallToolResult, any, error) {

	log.Printf("[INFO] Getting tables and views.")

	objList, err := h.repository.GetTablesAndViews(ctx)
	if err != nil {
		log.Printf("[ERROR] Error getting tables and views from the database: %v", err)
		return nil, nil, fmt.Errorf("Error getting tables and views from the database: %w", err)
	}

	payload, _ := json.MarshalIndent(objList, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(payload)},
		},
	}, nil, nil

}

// ---------------------------------------------------------------------
// Returns table relations for a given table
// ---------------------------------------------------------------------
func (h *Handler) DescribeTableRelationsToolHandler(
	ctx context.Context, 
	req *mcp.CallToolRequest, 
	input TableInput,
)(*mcp.CallToolResult, any, error) {

	// Validates the input table name
	if !utils.IsValidIdentifier(input.Table) {
		log.Printf("[ERROR] invalid table name %s", input.Table)
		return nil, nil, errors.New("invalid table name")
	}

	// Get foreign keys for the specified table
	outgoing, err := h.repository.GetForeignKeys(ctx, input.Table)
	if err != nil {
		log.Printf("[ERROR] Error getting foreign keys for table %s: %v", input.Table, err)
		return nil, nil, fmt.Errorf("Error getting foreign keys for table %s: %w", input.Table, err)
	}

	allTables, err := h.repository.GetTablesExceptOne(ctx, input.Table)
	if err != nil {
		log.Printf("[ERROR] Error getting related tables (%s): %v", input.Table, err)
		return nil, nil, fmt.Errorf("Error getting related tables (%s): %w", input.Table, err)
	}

	type Incoming struct {
		SourceTable string `json:"source_table"`
		FromCol     string `json:"from_col"`
		ToCol       string `json:"to_col"`
	}
	var incoming []Incoming

	for _, tName := range allTables {
		if !utils.IsValidIdentifier(tName) {
			continue
		}

		// Get foreign keys for the current table
		fks, err := h.repository.GetForeignKeys(ctx, tName)
		if err != nil {
			log.Printf("[ERROR] Error getting foreign keys for table %s: %v", tName, err)
			return nil, nil, fmt.Errorf("Error getting foreign keys for table %s: %w", tName, err)
		}

		for _, fk := range fks {

			if strings.EqualFold(fk.Table, input.Table) {
				incoming = append(incoming, Incoming{
					SourceTable: tName,
					FromCol:     fk.FromColumn,
					ToCol:       *fk.ToColumn,
				})
			}
		}
	}

	result := map[string]any{
		"table":                 input.Table,
		"outgoing_foreign_keys": outgoing,
		"incoming_references":   incoming,
	}

	payload, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(payload)}},
	}, nil, nil

}

// ---------------------------------------------------------------------
// executes SQL SELECT or WITH query and returns the result
// ---------------------------------------------------------------------
func (h *Handler) ExecuteReadOnlySQLToolHandler(
	ctx context.Context, 
	req *mcp.CallToolRequest, 
	input QueryInput,
) (*mcp.CallToolResult, any, error) {
	if err := utils.IsReadOnlySQL(input.SQL); err != nil {
		log.Printf("[ERROR] ExecuteReadOnlySQLToolHandler: Error in SQL query(%s): %v", input.SQL, err)
		return nil, nil, err
	}

	// Executes query
	records, err := h.repository.ExecuteReadOnlySQL(ctx, input.SQL, input.Limit)
	if err != nil {
		log.Printf("[ERROR] ExecuteReadOnlySQLToolHandler: Error executing SQL query(%s): %v", input.SQL, err)
		return nil, nil, err
	}

	payload, _ := json.MarshalIndent(records, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(payload)}},
	}, nil, nil

}
