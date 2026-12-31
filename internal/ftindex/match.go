package ftindex

import (
	"strings"

	utils "github.com/realTristan/hermes/utils"
)

// HasPhrase is a function that checks if any of the values in an entry contain a query.
// Parameters:
//   - item (map[string]any): The entry to check.
//   - query (string): The normalized query.
//
// Returns:
//   - bool: true if one of the values contains the query, false otherwise.
func HasPhrase(item map[string]any, query string) bool {
	for _, value := range item {
		if v, ok := value.(string); ok && utils.ContainsPhrase(v, query) {
			return true
		}
	}

	return false
}

// HasValue is a function that checks if any of the fields in a schema contain a query.
// Parameters:
//   - item (map[string]any): The entry to check.
//   - query (string): The lowercase query.
//   - schema (map[string]bool): The fields to check. If this is empty, then all of them are checked.
//
// Returns:
//   - bool: true if one of the fields contains the query, false otherwise.
func HasValue(item map[string]any, query string, schema map[string]bool) bool {
	var checkAll bool = len(schema) == 0

	for key, value := range item {
		if !checkAll && !schema[key] {
			continue
		}

		if ValueContains(value, query) {
			return true
		}
	}

	return false
}

// ValueContains is a function that checks if a value is a string that contains a query.
// Parameters:
//   - value (any): The value to check.
//   - query (string): The lowercase query.
//
// Returns:
//   - bool: true if the value contains the query, false otherwise.
func ValueContains(value any, query string) bool {
	v, ok := value.(string)

	return ok && strings.Contains(strings.ToLower(v), query)
}
