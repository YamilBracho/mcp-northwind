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

type TopSellingInput struct {
	GroupBy   string `json:"group_by" jsonschema:"Group results by 'product' or 'category'"`
	Metric    string `json:"metric,omitempty" jsonschema:"Ranking metric: 'quantity' (units sold) or 'revenue' (net sales). Default 'quantity'"`
	StartDate string `json:"start_date,omitempty" jsonschema:"Inclusive start date in YYYY-MM-DD format (optional)"`
	EndDate   string `json:"end_date,omitempty" jsonschema:"Inclusive end date in YYYY-MM-DD format (optional)"`
	TopN      int    `json:"top_n,omitempty" jsonschema:"Number of top items to return (default 10, max 50)"`
}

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
