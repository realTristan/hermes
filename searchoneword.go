package hermes

import (
	"github.com/realTristan/hermes/internal/ftindex"
	utils "github.com/realTristan/hermes/utils"
)

// SearchOneWord searches for a single word in the FullText struct's data and returns a list of maps containing the search results.
// Parameters:
//   - c (c *Cache): A pointer to the Cache struct
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - []map[string]any: A slice of maps where each map represents a data record that matches the given query.
//     The keys of the map correspond to the column names of the data that were searched and returned in the result.
//   - error: An error if the query or limit is invalid or if the full-text is not initialized.
func (c *Cache) SearchOneWord(sp SearchParams) ([]map[string]any, error) {
	// Lowercase the query, and remove any extra whitespace
	sp.Query = utils.NormalizeQuery(sp.Query)

	if err := sp.validate(); err != nil {
		return []map[string]any{}, err
	}

	// Lock the mutex
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	// Check if the full-text is initialized
	if c.ft == nil {
		return []map[string]any{}, errInfoNotInitialized
	}

	return c.searchOneWord(sp), nil
}

// searchOneWord searches for a single word in the FullText struct's data and returns a list of maps containing the search results.
// Parameters:
//   - c (c *Cache): A pointer to the Cache struct
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - []map[string]any: A slice of maps where each map represents a data record that matches the given query.
//     The keys of the map correspond to the column names of the data that were searched and returned in the result.
func (c *Cache) searchOneWord(sp SearchParams) []map[string]any {
	if sp.Strict {
		return c.entries(ftindex.SearchExact(c.ft.storage, sp.Query, sp.Limit))
	}

	return c.entries(ftindex.SearchContaining(c.ft.storage, c.ft.words, sp.Query, sp.Limit))
}

// entries is a method of the Cache struct that returns the cache entries for a slice of full-text indices.
// This function is not thread-safe, and should only be called from an exported function.
//
// Parameters:
//   - indices ([]int): The full-text indices of the entries.
//
// Returns:
//   - []map[string]any: The entries, in the same order as the indices.
func (c *Cache) entries(indices []int) []map[string]any {
	var result []map[string]any = make([]map[string]any, len(indices))

	for i, index := range indices {
		var key string = c.ft.indices[index]

		result[i] = c.data[key]
	}

	return result
}
