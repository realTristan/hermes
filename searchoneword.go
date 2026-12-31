package hermes

import (
	"errors"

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

	// If the query is empty, return an error
	if len(sp.Query) == 0 {
		return []map[string]any{}, errors.New("invalid query")
	}

	// If no limit is provided, set it to 10
	if sp.Limit == 0 {
		sp.Limit = 10
	} else if sp.Limit < 0 {
		return []map[string]any{}, errors.New("invalid limit")
	}

	// Lock the mutex
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	// Check if the full-text is initialized
	if c.ft == nil {
		return []map[string]any{}, errors.New("full-text is not initialized")
	}

	// Search the data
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
	// Define variables
	var result []map[string]any = []map[string]any{}

	// If the user wants a strict search, just return the result
	// straight from the cache
	if sp.Strict {
		return c.searchOneWordStrict(result, sp)
	}

	// Define a map to store the indices that have already been added
	var alreadyAdded map[int]struct{} = map[int]struct{}{}

	// Loop through the words
	for _, word := range c.ft.words {
		switch {
		case len(result) >= sp.Limit:
			return result
		case !utils.Contains(word, sp.Query):
			continue
		}

		// Loop through the cache indices
		if index, ok := c.ft.storage[word].(int); ok {
			if _, ok := alreadyAdded[index]; ok {
				continue
			}
			result = append(result, c.data[c.ft.indices[index]])
			alreadyAdded[index] = struct{}{}
			continue
		}

		var indices []int = c.ft.storage[word].([]int)
		for j := 0; j < len(indices) && len(result) < sp.Limit; j++ {
			if _, ok := alreadyAdded[indices[j]]; ok {
				continue
			}

			// Else, append the index to the result
			result = append(result, c.data[c.ft.indices[indices[j]]])
			alreadyAdded[indices[j]] = struct{}{}
		}
	}

	// Return the result
	return result
}

// searchOneWordStrict is a method of the Cache struct that searches for a single word in the cache and returns the results.
// This function is not thread-safe.
//
// Parameters:
//   - c (c *Cache): A pointer to the Cache struct
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - A slice of map[string]any representing the search results.
func (c *Cache) searchOneWordStrict(result []map[string]any, sp SearchParams) []map[string]any {
	switch v := c.ft.storage[sp.Query].(type) {
	case int:
		result = append(result, c.data[c.ft.indices[v]])
	case []int:
		for i := 0; i < len(v) && i < sp.Limit; i++ {
			result = append(result, c.data[c.ft.indices[v[i]]])
		}
	}

	// Return the result
	return result
}
