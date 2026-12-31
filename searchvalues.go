package hermes

import (
	"strings"

	"github.com/realTristan/hermes/internal/ftindex"
)

// SearchValues searches for all records containing the given query in the specified schema with a limit of results to return.
// Parameters:
//   - c (c *Cache): A pointer to the Cache struct
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - []map[string]any: A slice of maps where each map represents a data record that matches the given query.
//     The keys of the map correspond to the column names of the data that were searched and returned in the result.
//   - error: An error if the query or limit is invalid
func (c *Cache) SearchValues(sp SearchParams) ([]map[string]any, error) {
	if err := sp.validate(); err != nil {
		return []map[string]any{}, err
	}

	// Set the query to lowercase
	sp.Query = strings.ToLower(sp.Query)

	// Lock the mutex
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return c.searchValues(sp), nil
}

// searchValues searches for all records containing the given query in the specified schema with a limit of results to return.
// Parameters:
//   - c (c *Cache): A pointer to the Cache struct
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - []map[string]any: A slice of maps where each map represents a data record that matches the given query.
//     The keys of the map correspond to the column names of the data that were searched and returned in the result.
func (c *Cache) searchValues(sp SearchParams) []map[string]any {
	var result []map[string]any = []map[string]any{}

	for _, item := range c.data {
		if len(result) >= sp.Limit {
			break
		}

		if ftindex.HasValue(item, sp.Query, sp.Schema) {
			result = append(result, item)
		}
	}

	return result
}
