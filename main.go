// ---------------------------------------------------------------------
// main.go
// Entry point for the Northwind MCP server application.
//
// Yamil Bracho
// 2026-Dic-01
// ---------------------------------------------------------------------
package main

import (
	"context"
	"log"
	"os"

	"mcp-northwind/internal/database"
	"mcp-northwind/internal/handlers"
	"mcp-northwind/internal/repository"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	_ "modernc.org/sqlite"
)

func main() {
	log.SetOutput(os.Stderr)

	db, err := database.GetConnection(context.Background(), "northwind.db")
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()
	log.Println("[INFO] Database connection established.")

	repo := repository.NewRepository(db)
	log.Println("[INFO] Repository initialized.")

	handlers := handlers.NewHandler(repo)
	log.Println("[INFO] Handlers initialized.")

	// -----------------------------------------------------------------
	// Create MCP server instance
	// -----------------------------------------------------------------
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "northwind-explorerr",
		Version: "1.0.0",
	}, nil)
	log.Println("[INFO] MCP Server initialized.")

	// -----------------------------------------------------------------
	// Register list_objects tool
	// -----------------------------------------------------------------
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "list_objects",
			Description: "Returnsall tables and views in the database.",
		}, handlers.ListObjectsDBToolHandler)
	log.Println("[INFO] ListObjectsDBToolHandler registered.")

	// -----------------------------------------------------------------
	// Register describe_table_relations tool
	// -----------------------------------------------------------------
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "describe_table_relations",
			Description: "Inspect columns, foreign keys, and related tables for a given table.",
		},
		handlers.DescribeTableRelationsToolHandler)
	log.Println("[INFO] DescribeTableRelationsToolHandler registered.")

	// -----------------------------------------------------------------
	// Register execute_read_only_sql tool
	// -----------------------------------------------------------------
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "query_sqlite",
			Description: "Run a read-only SELECT or WITH query against Northwind SQLite",
		}, handlers.ExecuteReadOnlySQLToolHandler)
	log.Println("[INFO] ExecuteReadOnlySQLToolHandler registered.")

	// -----------------------------------------------------------------
	// Register top_selling_by_date_range tool
	// -----------------------------------------------------------------
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "top_selling_by_date_range",
			Description: "Get the top selling products or categories within a date range",
		},
		handlers.TopSellingByDateRangeToolHandler)
	log.Println("[INFO] TopSellingByDateRangeToolHandler registered.")

	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "sales_summary_by_period",
			Description: "Summarize Northwind sales (orders, units sold, gross/net revenue, and average order value) grouped by year, quarter, month, or day within an optional date range.",
		}, handlers.SalesSummaryByPeriodToolHandler)
	log.Println("[INFO] SalesSummaryByPeriodToolHandler registered.")

	// -----------------------------------------------------------------
	// Start server in (stdio)
	// -----------------------------------------------------------------
	log.Println("[INFO] MCP Server started.")

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("Error running MCP Server: %v", err)
	}

}
