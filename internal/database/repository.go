// ---------------------------------------------------------------------
// repository.go
// Handles database operations
// Use dependency injection to pass the database connection to the
//
// Yamil Bracho
// 2026-Dic-01
// ---------------------------------------------------------------------

package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"mcp-northwind/internal/domain"
	"strings"
)

// ---------------------------------------------------------------------
// Repository struct to hold the database connection
// ---------------------------------------------------------------------
type Repository struct {
	DB *sql.DB
}

// ---------------------------------------------------------------------
// NewRepository creates a new Repository instance with the provided
// database connection
// ---------------------------------------------------------------------
func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

// ---------------------------------------------------------------------
// returns a list of all tables and views in the database, excluding
// system tables.
// ---------------------------------------------------------------------
func (r *Repository) GetTablesAndViews(
	ctx context.Context,
) ([]domain.DbObject, error) {
	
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
// returns a list of foreign keys for the specified table
// ---------------------------------------------------------------------
func (r *Repository) GetForeignKeys(
	ctx context.Context, 
	tableName string,
) ([]domain.ForeignKeyInfo, error) {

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

// ---------------------------------------------------------------------
// returns a list of all tables in the database, excluding system tables
// and the specified table to exclude.
// ---------------------------------------------------------------------
func (r *Repository) GetTablesExceptOne(
	ctx context.Context, 
	excludeTable string,
)([]string, error) {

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

// ---------------------------------------------------------------------
// executes SQL SELECT or WITH query and returns the result
// Returns a slice of maps, where each map represents a row with column
// names as keys and their corresponding values.
// ---------------------------------------------------------------------
func (r *Repository) ExecuteReadOnlySQL(
	ctx context.Context, 
	sqlQuery string, 
	limit int,
)([]map[string]any, error) {

	// Adjust limit to be within the allowed range
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	cleanSQL := strings.TrimSuffix(strings.TrimSpace(sqlQuery), ";")
	wrapped := fmt.Sprintf("SELECT * FROM (%s) AS q LIMIT ?", cleanSQL)

	rows, err := r.DB.QueryContext(ctx, wrapped, limit)
	if err != nil {
		log.Printf("[ERROR] ExecuteReadOnlySQL: Error executing SQL query(%s): %v", wrapped, err)
		return nil, err
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		log.Printf("[ERROR] ExecuteReadOnlySQL: Error getting columns: %v", err)
		return nil, err
	}

	var records []map[string]any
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
		records = append(records, rowMap)
	}

	if err := rows.Err(); err != nil {
		log.Printf("[ERROR] ExecuteReadOnlySQL: Error after for rows.Next(): %v", err)
		return nil, err
	}

	return records, nil

}

// ---------------------------------------------------------------------
// GetProductCategorySales retrieves the top-selling products or
// categories
// within a specified date range, based on the provided input parameters.
// ---------------------------------------------------------------------
func (r *Repository) GetProductCategorySales(
	ctx context.Context, 
	input domain.TopSellingInput,
)(map[string]any, error) {

	// Validate input parameters
	groupBy, metric, topN, err := normalizeTopSellingInput(input)
	if err != nil {
		return nil, err
	}

	 query, args := buildProductCategorySalesQuery(
        input,
        groupBy,
        metric,
        topN,
    )

	items, err := r.queryProductCategorySales(ctx, query, args, metric)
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
// queryProductCategorySales executes the SQL query to retrieve 
// top-selling products or categories and returns a slice of 
// TopSellingItem.
// ---------------------------------------------------------------------
func (r *Repository) queryProductCategorySales(
    ctx context.Context,
    query string,
    args []any,
    metric string,
) ([]domain.TopSellingItem, error) {

    rows, err := r.DB.QueryContext(ctx, query, args...)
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

// ---------------------------------------------------------------------
// buildProductCategorySalesQuery constructs the SQL query for 
// retrieving top-selling products or categories based on the provided 
// input parameters.
// ---------------------------------------------------------------------
func buildProductCategorySalesQuery(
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


