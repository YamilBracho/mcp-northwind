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

/*
type ColumnInfo struct {
	Position     int     `json:"position"`
	Name         string  `json:"name"`
	DataType     string  `json:"data_type"`
	NotNull      bool    `json:"not_null"`
	DefaultValue *string `json:"default_value,omitempty"`
	PrimaryKey   int     `json:"primary_key_position"`
}

type IndexInfo struct {
	Name    string `json:"name"`
	Unique  bool   `json:"unique"`
	Origin  string `json:"origin"`
	Partial bool   `json:"partial"`
}

type ForeignKeyInfo struct {
	ID         int     `json:"id"`
	Sequence   int     `json:"sequence"`
	Table      string  `json:"referenced_table"`
	FromColumn string  `json:"from_column"`
	ToColumn   *string `json:"to_column,omitempty"`
	OnUpdate   string  `json:"on_update"`
	OnDelete   string  `json:"on_delete"`
	Match      string  `json:"match"`
}

type TableMetadata struct {
	Name        string           `json:"name"`
	Columns     []ColumnInfo     `json:"columns"`
	Indexes     []IndexInfo      `json:"indexes"`
	ForeignKeys []ForeignKeyInfo `json:"foreign_keys"`
}

type ViewMetadata struct {
	Name    string       `json:"name"`
	SQL     string       `json:"definition"`
	Columns []ColumnInfo `json:"columns"`
}
*/
