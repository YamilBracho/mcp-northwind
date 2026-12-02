package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"mcp-northwind/internal/domain"
	"strings"
)

// ----------------------------------------------------------------------
// GetSalesSummaryByPeriod retrieves a summary of sales data grouped by
// the specified period (year, quarter, month, or day) within an optional
// date range and country filter.
// ----------------------------------------------------------------------
func (r *Repository) GetSalesSummaryByPeriod(
	ctx context.Context,
	input domain.SalesSummaryInput,
) (domain.GetSalesSummaryByPeriodDTO, error) {

	period, periodExpr, err := normalizeSalesSummaryInput(input)
	if err != nil {
		return domain.GetSalesSummaryByPeriodDTO{}, err
	}

	sqlQuery, args, err := buildSalesSummarySQL(input, periodExpr)
	if err != nil {
		return domain.GetSalesSummaryByPeriodDTO{}, err
	}

	salesSummaryResult, err := executeGetSalesSummaryByPeriodSQL(ctx, r.DB, sqlQuery, args)
	if err != nil {
		return domain.GetSalesSummaryByPeriodDTO{}, err
	}

	result := domain.GetSalesSummaryByPeriodDTO{
		Period:    period,
		StartDate: input.StartDate,
		EndDate:   input.EndDate,
		Country:   input.Country,
		Totals: map[string]any{
			"periods_count":   len(salesSummaryResult.Periods),
			"order_count":     salesSummaryResult.TotalOrders,
			"units_sold":      salesSummaryResult.TotalUnits,
			"gross_revenue":   math.Round(salesSummaryResult.TotalGross*100) / 100,
			"net_revenue":     math.Round(salesSummaryResult.TotalNet*100) / 100,
			"avg_order_value": salesSummaryResult.OverallAvgOrder,
		},
		Series: salesSummaryResult.Periods,
	}

	return result, nil

}

// ---------------------------------------------------------------------
// Validates and make suitable input
// ---------------------------------------------------------------------
func normalizeSalesSummaryInput(
	input domain.SalesSummaryInput,
) (string, string, error) {

	period := strings.ToLower(strings.TrimSpace(input.Period))
	if period == "" {
		period = "month"
	}

	var periodExpr string
	switch period {
	case "year":
		periodExpr = "substr(o.OrderDate, 1, 4)"
	case "month":
		periodExpr = "substr(o.OrderDate, 1, 7)"
	case "day":
		periodExpr = "substr(o.OrderDate, 1, 10)"
	case "quarter":
		periodExpr = `(substr(o.OrderDate, 1, 4) || '-Q' || ((CAST(substr(o.OrderDate, 6, 2) AS INTEGER) + 2) / 3))`
	default:
		return "", "", errors.New("[ERROR] GetSalesSummaryByPeriod: period must be one of: 'year', 'quarter', 'month', 'day'")
	}

	return period, periodExpr, nil
}

// ---------------------------------------------------------------------
// Builds SQL statement
// ---------------------------------------------------------------------
func buildSalesSummarySQL(
	input domain.SalesSummaryInput,
	periodExpr string,
) (string, []any, error) {

	var whereClauses []string
	var args []any

	if start := strings.TrimSpace(input.StartDate); start != "" {
		whereClauses = append(whereClauses, "substr(o.OrderDate, 1, 10) >= ?")
		args = append(args, start)
	}
	if end := strings.TrimSpace(input.EndDate); end != "" {
		whereClauses = append(whereClauses, "substr(o.OrderDate, 1, 10) <= ?")
		args = append(args, end)
	}
	if country := strings.TrimSpace(input.Country); country != "" {
		whereClauses = append(whereClauses, "LOWER(o.ShipCountry) = LOWER(?)")
		args = append(args, country)
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	query := fmt.Sprintf(`
		WITH order_totals AS (
			SELECT
				o.OrderID,
				%s AS period_key,
				COALESCE(SUM(od.Quantity), 0) AS order_units,
				COALESCE(SUM(od.UnitPrice * od.Quantity), 0) AS order_gross,
				COALESCE(SUM(od.UnitPrice * od.Quantity * (1.0 - od.Discount)), 0) AS order_net
			FROM Orders o
			INNER JOIN "Order Details" od ON od.OrderID = o.OrderID
			%s
			GROUP BY o.OrderID, period_key
		)
		SELECT
			period_key AS period,
			COUNT(OrderID) AS order_count,
			COALESCE(SUM(order_units), 0) AS units_sold,
			ROUND(COALESCE(SUM(order_gross), 0), 2) AS gross_revenue,
			ROUND(COALESCE(SUM(order_net), 0), 2) AS net_revenue,
			ROUND(COALESCE(AVG(order_net), 0), 2) AS avg_order_value
		FROM order_totals
		GROUP BY period_key
		ORDER BY period_key ASC
	`, periodExpr, whereSQL)

	return query, args, nil
}

// ---------------------------------------------------------------------
// Execute SQL Statement
// ---------------------------------------------------------------------
func executeGetSalesSummaryByPeriodSQL(
	ctx context.Context,
	db *sql.DB,
	query string,
	args []any,
) (domain.SalesSummaryResult, error) {

	emptyResult := domain.SalesSummaryResult{}

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return emptyResult, fmt.Errorf("[ERROR] GetSalesSummaryByPeriod: failed to query sales summary: %w", err)
	}
	defer rows.Close()

	result := domain.SalesSummaryResult{
		Periods:         []domain.SalesPeriodRow{},
		TotalOrders:     0,
		TotalUnits:      0,
		TotalGross:      0,
		TotalNet:        0,
		OverallAvgOrder: 0,
	}

	for rows.Next() {
		var r domain.SalesPeriodRow

		if err := rows.Scan(
			&r.Period,
			&r.OrderCount,
			&r.UnitsSold,
			&r.GrossRevenue,
			&r.NetRevenue,
			&r.AvgOrderValue,
		); err != nil {
			return emptyResult, fmt.Errorf("[ERROR] GetSalesSummaryByPeriod: failed to scan summary row: %w", err)
		}

		result.Periods = append(result.Periods, r)
		result.TotalOrders += r.OrderCount
		result.TotalUnits += r.UnitsSold
		result.TotalGross += r.GrossRevenue
		result.TotalNet += r.NetRevenue
	}

	if err := rows.Err(); err != nil {
		return emptyResult, fmt.Errorf("[ERROR] GetSalesSummaryByPeriod: failed to iterate over rows: %w", err)
	}

	if result.TotalOrders > 0 {
		result.OverallAvgOrder = math.Round((result.TotalNet/float64(result.TotalOrders))*100) / 100
	}

	return result, nil
}
