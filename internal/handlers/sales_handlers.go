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
	"mcp-northwind/internal/domain"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ---------------------------------------------------------------------
// TopSellingByDateRangeToolHandler handles the
// "top_selling_by_date_range" tool.
// It retrieves the top-selling products or categories within a specified
// date range.
// ---------------------------------------------------------------------
func (h *Handler) TopSellingByDateRangeToolHandler(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input domain.TopSellingInput,
) (*mcp.CallToolResult, any, error) {

	response, err := h.repository.GetProductCategorySales(ctx, input)
	payload, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return nil, nil, err
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(payload)}},
	}, nil, nil
}

// ---------------------------------------------------------------------
// SalesSummaryByPeriodToolHandler handles the
// "sales_summary_by_period" tool.
// It retrieves a summary of sales data aggregated by a specified period
// (e.g., daily, weekly, monthly).
// ---------------------------------------------------------------------
func (h *Handler) SalesSummaryByPeriodToolHandler(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input domain.SalesSummaryInput,
) (*mcp.CallToolResult, any, error) {

	response, err := h.repository.GetSalesSummaryByPeriod(ctx, input)
	payload, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return nil, nil, err
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(payload)}},
	}, nil, nil

}
