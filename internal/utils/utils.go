// ---------------------------------------------------------------------
// some useful utility functions for the MCP Tool
//
// Yamil Bracho
// 2026-Dic-01
// ---------------------------------------------------------------------
 
package utils

import (
	"errors"
	"regexp"
	"strings"
)


// ---------------------------------------------------------------------
// Validates if the provided identifier is valid (alphanumeric and 
// underscores).
// ---------------------------------------------------------------------
func IsValidIdentifier(identifier string) bool {
	if identifier == "" {
		return false
	}

	identRegex := regexp.MustCompile(`^[A-Za-z0-9_]+$`)
	return identRegex.MatchString(identifier)
}

// ---------------------------------------------------------------------
// Validates if the provided SQL query is read-only (SELECT or WITH).
// ---------------------------------------------------------------------
func IsReadOnlySQL(sqlQuery string) error {
	trimmed := strings.TrimSpace(sqlQuery)
	trimmed = strings.TrimSuffix(trimmed, ";")

	if strings.Contains(trimmed, ";") {
		return errors.New("multiple SQL statements are not allowed")
	}

	upper := strings.ToUpper(trimmed)
	if !strings.HasPrefix(upper, "SELECT") && !strings.HasPrefix(upper, "WITH") {
		return errors.New("only read-only SELECT or WITH queries are allowed")
	}

	return nil
}
