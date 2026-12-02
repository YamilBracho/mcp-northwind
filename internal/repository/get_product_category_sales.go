package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"mcp-northwind/internal/domain"
	"strings"
)

// ---------------------------------------------------------------------
// GetProductCategorySales retrieves the top-selling products or
// categories
// within a specified date range, based on the provided input parameters.
// ---------------------------------------------------------------------
func (r *Repository) GetProductCategorySales(
	ctx context.Context,
	input domain.TopSellingInput,
) (map[string]any, error) {

	// Validate input parameters
	groupBy, metric, topN, err := normalizeTopSellingInput(input)
	if err != nil {
		return nil, err
	}

	query, args := buildProductCategorySalesSQL(
		input,
		groupBy,
		metric,
		topN,
	)

	items, err := executedProductCategorySalesSQL(ctx, r.DB, query, args, metric)
	if err != nil {
		return nil, err
	}

	response := map[string]any{
		"group_by":   groupBy,
		"metric":     metric,
		"start_date": input.StartDate,
		"end_date":   input.EndDate,
		"count":      len(items),
		"items":      items,
	}

	return response, nil

}

// ---------------------------------------------------------------------
// Normalizes and validates the TopSellingInput parameters.
// Returns normalized groupBy, metric, topN, and any validation error.
// ---------------------------------------------------------------------
func normalizeTopSellingInput(
	input domain.TopSellingInput,
) (string, string, int, error) {

	// Validate input parameters
	groupBy := strings.ToLower(strings.TrimSpace(input.GroupBy))
	if groupBy != "product" && groupBy != "category" {
		return "", "", 0, errors.New("[Error] QuerySalesProductCategory: group_by must be 'product' or 'category'")
	}

	metric := strings.ToLower(strings.TrimSpace(input.Metric))
	if metric == "" {
		metric = "quantity"
	}
	if metric != "quantity" && metric != "revenue" {
		return "", "", 0, errors.New("[Error] QuerySalesProductCategory: metric must be 'quantity' or 'revenue'")
	}

	topN := input.TopN
	if topN <= 0 {
		topN = 10
	}
	if topN > 50 {
		topN = 50
	}

	return groupBy, metric, topN, nil
}

// ---------------------------------------------------------------------
// buildProductCategorySalesQuery constructs the SQL query for
// retrieving top-selling products or categories based on the provided
// input parameters.
// ---------------------------------------------------------------------
func buildProductCategorySalesSQL(
	input domain.TopSellingInput,
	groupBy string,
	metric string,
	topN int,
) (string, []any) {

	var selectCols, groupCols string

	if groupBy == "product" {
		selectCols = `
            p.ProductID AS id,
            p.ProductName AS name,
            COALESCE(c.CategoryName, '') AS extra_info
        `
		groupCols = `p.ProductID, p.ProductName, c.CategoryName`
	} else {
		selectCols = `
            c.CategoryID AS id,
            c.CategoryName AS name,
            COALESCE(c.Description, '') AS extra_info
        `
		groupCols = `c.CategoryID, c.CategoryName, c.Description`
	}

	orderExpr := "units_sold DESC, net_revenue DESC"

	if metric == "revenue" {
		orderExpr = "net_revenue DESC, units_sold DESC"
	}

	var whereClauses []string
	var args []any

	startDate := strings.TrimSpace(input.StartDate)
	endDate := strings.TrimSpace(input.EndDate)

	if startDate != "" {
		whereClauses = append(
			whereClauses,
			"substr(o.OrderDate, 1, 10) >= ?",
		)
		args = append(args, startDate)
	}

	if endDate != "" {
		whereClauses = append(
			whereClauses,
			"substr(o.OrderDate, 1, 10) <= ?",
		)
		args = append(args, endDate)
	}

	whereSQL := ""

	if len(whereClauses) > 0 {
		whereSQL = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	args = append(args, topN)

	query := fmt.Sprintf(`
        SELECT
            %s,
            COALESCE(SUM(od.Quantity), 0) AS units_sold,
            COUNT(DISTINCT o.OrderID) AS order_count,
            ROUND(
                COALESCE(
                    SUM(od.UnitPrice * od.Quantity * (1.0 - od.Discount)),
                    0
                ),
                2
            ) AS net_revenue
        FROM "Order Details" od
        INNER JOIN Orders o ON o.OrderID = od.OrderID
        INNER JOIN Products p ON p.ProductID = od.ProductID
        LEFT JOIN Categories c ON c.CategoryID = p.CategoryID
        %s
        GROUP BY %s
        ORDER BY %s
        LIMIT ?
    `, selectCols, whereSQL, groupCols, orderExpr)

	return query, args
}

// ---------------------------------------------------------------------
// queryProductCategorySales executes the SQL query to retrieve
// top-selling products or categories and returns a slice of
// TopSellingItem.
// ---------------------------------------------------------------------
func executedProductCategorySalesSQL(
	ctx context.Context,
	db *sql.DB,
	query string,
	args []any,
	metric string,
) ([]domain.TopSellingItem, error) {

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to query top selling items: %w",
			err,
		)
	}
	defer rows.Close()

	var items []domain.TopSellingItem

	for rows.Next() {
		var item domain.TopSellingItem

		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.ExtraInfo,
			&item.UnitsSold,
			&item.OrderCount,
			&item.NetRevenue,
		); err != nil {
			return nil, fmt.Errorf(
				"failed to scan row: %w",
				err,
			)
		}

		item.Rank = len(items) + 1

		if metric == "revenue" {
			item.MetricValue = item.NetRevenue
		} else {
			item.MetricValue = item.UnitsSold
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"failed to iterate rows: %w",
			err,
		)
	}

	return items, nil
}
