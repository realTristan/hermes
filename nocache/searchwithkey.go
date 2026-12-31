package nocache

import (
	"strings"

	"github.com/realTristan/hermes/internal/ftindex"
)

// SearchWithKey searches for all records containing the given query in the specified key column with a limit of results to return.
// The search result is limited to the specified number of entries.
// Parameters:
//   - query (string): The search query to use. This string will be searched for as a substring in the data value associated with the given key.
//   - key (string): The name of the key in the data whose data value should be searched.
//   - limit (int): The maximum number of search results to return. If the number of matching results exceeds this limit, the excess results will be ignored.
//
// Returns:
//   - []map[string]any: A slice of maps where each map represents a data record that matches the given query.
//     The keys of the map correspond to the column names of the data that were searched and returned in the result.
//   - error: An error if the query, key or limit is invalid.
func (ft *FullText) SearchWithKey(query string, key string, limit int) ([]map[string]any, error) {
	if len(key) == 0 {
		return []map[string]any{}, errInvalidKey
	}

	if err := validateSearch(query, limit); err != nil {
		return []map[string]any{}, err
	}

	// Set the query to lowercase
	query = strings.ToLower(query)

	// Lock the mutex
	ft.mutex.RLock()
	defer ft.mutex.RUnlock()

	return ft.searchWithKey(query, key, limit), nil
}

// searchWithKey searches for all occurrences of the given query string in the FullText object's data associated with the specified key.
// The search is done by looking for the query as a substring in the data value associated with the given key.
// The search result is limited to the specified number of entries.
// Parameters:
//   - query (string): The search query to use. This string will be searched for as a substring in the data value associated with the given key.
//   - key (string): The name of the key in the data whose data value should be searched.
//   - limit (int): The maximum number of search results to return. If the number of matching results exceeds this limit, the excess results will be ignored.
//
// Returns:
//   - []map[string]any: An array of maps representing the search results. Each map contains key-value pairs
//     from the entry in the data that matched the search query. If no results are found, an empty array is returned.
//   - error: An error object. If no error occurs, this will be nil.
//
// Note: The search is case-insensitive.
func (ft *FullText) searchWithKey(query string, key string, limit int) []map[string]any {
	var result []map[string]any = []map[string]any{}

	for _, item := range ft.data {
		if len(result) >= limit {
			break
		}

		if ftindex.ValueContains(item[key], query) {
			result = append(result, item)
		}
	}

	return result
}
