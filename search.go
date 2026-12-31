package hermes

import (
	"maps"

	"github.com/realTristan/hermes/internal/ftindex"
)

// SearchParams is a struct that contains the search parameters for the Cache search methods.
type SearchParams struct {
	// The search query
	Query string
	// The limit of search results to return. The default is 10
	Limit int
	// A boolean to indicate whether the search should be strict or not
	Strict bool
	// A map containing the schema to search for
	Schema map[string]bool
	// Key to search in
	Key string
}

// defaultLimit is the limit of search results if none is provided.
const defaultLimit int = 10

// withDefaults is a method of the SearchParams struct that returns the parameters with the default limit if there is none.
func (sp SearchParams) withDefaults() ftindex.SearchParams {
	if sp.Limit == 0 {
		sp.Limit = defaultLimit
	}

	return ftindex.SearchParams(sp)
}

// Search is a method of the Cache struct that searches for a query by splitting the query into separate words and returning the search results.
// Parameters:
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - []map[string]any: A slice of maps containing the search results.
//   - error: An error if the query or limit is invalid, or if the full-text is not initialized.
//
// If the query has more than one word, or punctuation like in "student's", then the results are the entries that have a value
// containing the entire query. If there's more than one word, then the first one has to be a full word. The strict parameter
// only applies to queries with a single word and no punctuation.
//
// The returned maps are the ones stored in the cache. They must not be modified.
func (c *Cache) Search(sp SearchParams) ([]map[string]any, error) {
	var params ftindex.SearchParams = sp.withDefaults()

	if err := params.NormalizeWords(); err != nil {
		return []map[string]any{}, err
	}

	c.mutex.RLock()
	defer c.mutex.RUnlock()

	if c.ft == nil {
		return []map[string]any{}, errSearchNotInitialized
	}

	return c.ft.words.Search(&c.ft.records, params), nil
}

// SearchOneWord searches for a single word in the FullText struct's data and returns a list of maps containing the search results.
// Parameters:
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - []map[string]any: A slice of maps where each map represents a data record that matches the given query.
//     The keys of the map correspond to the column names of the data that were searched and returned in the result.
//   - error: An error if the query or limit is invalid or if the full-text is not initialized.
func (c *Cache) SearchOneWord(sp SearchParams) ([]map[string]any, error) {
	var params ftindex.SearchParams = sp.withDefaults()

	if err := params.NormalizeWords(); err != nil {
		return []map[string]any{}, err
	}

	c.mutex.RLock()
	defer c.mutex.RUnlock()

	if c.ft == nil {
		return []map[string]any{}, errInfoNotInitialized
	}

	return c.ft.words.SearchOneWord(&c.ft.records, params), nil
}

// SearchValues searches for all records containing the given query in the specified schema with a limit of results to return.
// Parameters:
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - []map[string]any: A slice of maps where each map represents a data record that matches the given query.
//     The keys of the map correspond to the column names of the data that were searched and returned in the result.
//   - error: An error if the query or limit is invalid
func (c *Cache) SearchValues(sp SearchParams) ([]map[string]any, error) {
	var params ftindex.SearchParams = sp.withDefaults()

	if err := params.NormalizeValue(); err != nil {
		return []map[string]any{}, err
	}

	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return ftindex.SearchValues(maps.Values(c.data), params), nil
}

// SearchWithKey searches for all records containing the given query in the specified key column with a limit of results to return.
// Parameters:
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - []map[string]any: A slice of maps containing the search results
//   - error: An error if the key, query or limit is invalid
func (c *Cache) SearchWithKey(sp SearchParams) ([]map[string]any, error) {
	var params ftindex.SearchParams = sp.withDefaults()

	if err := params.NormalizeKey(); err != nil {
		return []map[string]any{}, err
	}

	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return ftindex.SearchWithKey(maps.Values(c.data), params), nil
}
