// ---------------------------------------------------------------------
// meta_types.go
// Defines the data structures for database metadata and DTO types used
// in the Northwind application.
//
// Yamil Bracho
// 2026-Dic-01
// ---------------------------------------------------------------------

package domain

type DbObject struct {
	Name string
	Type string
}

type ForeignKeyInfo struct {
	ID         int     `json:"id"`
	Sequence   int     `json:"seq"`
	Table      string  `json:"ref_table"`
	FromColumn string  `json:"from_column"`
	ToColumn   *string `json:"to_column,omitempty"`
	OnUpdate   string  `json:"on_update"`
	OnDelete   string  `json:"on_delete"`
	Match      string  `json:"match"`
}

// ---------------------------------------------------------------------
// TopSellingInput defines the input parameters for the
// "top_selling_by_date_range" tool.
// It specifies how to group results, the ranking metric, date range,
// and the number of top items to return.
// ---------------------------------------------------------------------
type TopSellingInput struct {
	GroupBy   string `json:"group_by" jsonschema:"Group results by 'product' or 'category'"`
	Metric    string `json:"metric,omitempty" jsonschema:"Ranking metric: 'quantity' (units sold) or 'revenue' (net sales). Default 'quantity'"`
	StartDate string `json:"start_date,omitempty" jsonschema:"Inclusive start date in YYYY-MM-DD format (optional)"`
	EndDate   string `json:"end_date,omitempty" jsonschema:"Inclusive end date in YYYY-MM-DD format (optional)"`
	TopN      int    `json:"top_n,omitempty" jsonschema:"Number of top items to return (default 10, max 50)"`
}

// ---------------------------------------------------------------------
// TopSellingItem defines the output structure for each top-selling
// product or category.
// It includes ranking, sales metrics, and optional extra information.
// ---------------------------------------------------------------------
type TopSellingItem struct {
	Rank        int     `json:"rank"`
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	ExtraInfo   string  `json:"extra_info,omitempty"`
	UnitsSold   float64 `json:"units_sold"`
	OrderCount  int     `json:"order_count"`
	NetRevenue  float64 `json:"net_revenue"`
	MetricValue float64 `json:"metric_value"`
}

// ---------------------------------------------------------------------
// SalesSummaryInput defines the input parameters for the
// "sales_summary_by_period" tool.
// It specifies the aggregation period, optional date range, and
// country filter.
// ---------------------------------------------------------------------
type SalesSummaryInput struct {
	Period    string `json:"period,omitempty" jsonschema:"Aggregation period: 'year', 'quarter', 'month', or 'day'. Default 'month'"`
	StartDate string `json:"start_date,omitempty" jsonschema:"Inclusive start date in YYYY-MM-DD format (optional)"`
	EndDate   string `json:"end_date,omitempty" jsonschema:"Inclusive end date in YYYY-MM-DD format (optional)"`
	Country   string `json:"country,omitempty" jsonschema:"Optional customer ship/billing country filter, e.g. Germany or Brazil"`
}

// ---------------------------------------------------------------------
// SalesPeriodRow defines the output structure for each aggregated sales
// period.
// It includes the period label, sales metrics, and average order value.
// ---------------------------------------------------------------------
type SalesPeriodRow struct {
	Period        string  `json:"period"`
	OrderCount    int     `json:"order_count"`
	UnitsSold     float64 `json:"units_sold"`
	GrossRevenue  float64 `json:"gross_revenue"`
	NetRevenue    float64 `json:"net_revenue"`
	AvgOrderValue float64 `json:"avg_order_value"`
}

type SalesSummaryResult struct {
	Periods         []SalesPeriodRow `json:"periods"`
	TotalOrders     int              `json:"total_orders"`
	TotalUnits      float64          `json:"total_units"`
	TotalGross      float64          `json:"total_gross"`
	TotalNet        float64          `json:"total_net"`
	OverallAvgOrder float64          `json:"overall_avg_order"`
}

type GetSalesSummaryByPeriodDTO struct {
	Period    string           `json:"period"`
	StartDate string           `json:"start_date"`
	EndDate   string           `json:"end_date"`
	Country   string           `json:"country"`
	Totals    map[string]any   `json:"totals"`
	Series    []SalesPeriodRow `json:"series"`
}
