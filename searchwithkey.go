package hermes

import (
	"strings"

	"github.com/realTristan/hermes/internal/ftindex"
)

// SearchWithKey searches for all records containing the given query in the specified key column with a limit of results to return.
// Parameters:
//   - c (c *Cache): A pointer to the Cache struct
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - []map[string]any: A slice of maps containing the search results
//   - error: An error if the key, query or limit is invalid
func (c *Cache) SearchWithKey(sp SearchParams) ([]map[string]any, error) {
	if len(sp.Key) == 0 {
		return []map[string]any{}, errInvalidKey
	}

	if err := sp.validate(); err != nil {
		return []map[string]any{}, err
	}

	// Set the query to lowercase
	sp.Query = strings.ToLower(sp.Query)

	// Lock the mutex
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return c.searchWithKey(sp), nil
}

// searchWithKey searches for all records containing the given query in the specified key column with a limit of results to return.
// Parameters:
//   - c (c *Cache): A pointer to the Cache struct
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - []map[string]any: A slice of maps containing the search results
func (c *Cache) searchWithKey(sp SearchParams) []map[string]any {
	var result []map[string]any = []map[string]any{}

	for _, item := range c.data {
		if len(result) >= sp.Limit {
			break
		}

		if ftindex.ValueContains(item[sp.Key], sp.Query) {
			result = append(result, item)
		}
	}

	return result
}
