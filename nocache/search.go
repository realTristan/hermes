package nocache

import (
	"slices"

	"github.com/realTristan/hermes/internal/ftindex"
)

// SearchParams is a struct that contains the search parameters for the Cache search methods.
type SearchParams struct {
	// The search query
	Query string
	// The limit of search results to return
	Limit int
	// A boolean to indicate whether the search should be strict or not
	Strict bool
	// A map containing the schema to search for
	Schema map[string]bool
	// Key to search in
	Key string
}

// Search searches for all occurrences of the given query string in the FullText object's data.
// The search result is limited to the specified number of entries.
// Parameters:
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - []map[string]any: A slice of maps where each map represents a data record that matches the given query.
//     The keys of the map correspond to the column names of the data that were searched and returned in the result.
//   - error: An error if the query or limit is invalid.
//
// If the query has more than one word, or punctuation like in "student's", then the results are the entries that have a value
// containing the entire query. If there's more than one word, then the first one has to be a full word. The strict parameter
// only applies to queries with a single word and no punctuation.
//
// The returned maps are the ones stored in the index. They must not be modified.
func (ft *FullText) Search(sp SearchParams) ([]map[string]any, error) {
	var params ftindex.SearchParams = ftindex.SearchParams(sp)

	if err := params.NormalizeWords(); err != nil {
		return []map[string]any{}, err
	}

	return ft.index.Search(&ft.store, params), nil
}

// SearchOneWord searches for a single query within the data using a full-text search approach.
// The search result is limited to the specified number of entries, and can optionally be filtered to only include exact matches.
// Parameters:
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - []map[string]any: An array of maps representing the search results. Each map contains key-value pairs
//     from the entry in the data that matched the search query. If no results are found, an empty array is returned.
//   - error: An error object. If no error occurs, this will be nil.
//
// Note: The search is case-insensitive.
func (ft *FullText) SearchOneWord(sp SearchParams) ([]map[string]any, error) {
	var params ftindex.SearchParams = ftindex.SearchParams(sp)

	if err := params.NormalizeWords(); err != nil {
		return []map[string]any{}, err
	}

	return ft.index.SearchOneWord(&ft.store, params), nil
}

// SearchValues searches for all occurrences of the given query string in the FullText object's data.
// This checks every value in the data, and not only the full-text fields.
// The search result is limited to the specified number of entries, and can optionally be filtered to only
// include keys that match a given schema.
// Parameters:
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - []map[string]any: An array of maps representing the search results. Each map contains key-value pairs
//     from the entry in the data that matched the search query. If no results are found, an empty array is returned.
//   - error: An error object. If no error occurs, this will be nil.
//
// Note: The search is case-insensitive.
func (ft *FullText) SearchValues(sp SearchParams) ([]map[string]any, error) {
	var params ftindex.SearchParams = ftindex.SearchParams(sp)

	if err := params.NormalizeValue(); err != nil {
		return []map[string]any{}, err
	}

	return ftindex.SearchValues(slices.Values(ft.store.items), params), nil
}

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
	var params ftindex.SearchParams = ftindex.SearchParams{
		Query: query,
		Limit: limit,
		Key:   key,
	}

	if err := params.NormalizeKey(); err != nil {
		return []map[string]any{}, err
	}

	return ftindex.SearchWithKey(slices.Values(ft.store.items), params), nil
}
