// ---------------------------------------------------------------------
// meta_types.go
// Defines the data structures for database metadata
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

