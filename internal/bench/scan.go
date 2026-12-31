// Package bench contains the parts that the benchmarks have in common.
package bench

import "strings"

// valueKey is the key of the text in a full-text map.
const valueKey string = "$hermes.value"

// Scan returns the number of full-text values that contain a query. It checks all of them without using
// an index, so that the searches have something to be compared with.
func Scan(items []map[string]any, query string) int {
	var results int = 0

	query = strings.ToLower(query)

	for _, item := range items {
		for _, value := range item {
			if containsQuery(value, query) {
				results++
			}
		}
	}

	return results
}

// containsQuery checks if a value is a full-text map that contains a lowercase query.
func containsQuery(value any, query string) bool {
	data, ok := value.(map[string]any)
	if !ok {
		return false
	}

	text, ok := data[valueKey].(string)

	return ok && strings.Contains(strings.ToLower(text), query)
}
