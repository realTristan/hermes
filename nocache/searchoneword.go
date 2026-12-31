package nocache

import (
	"github.com/realTristan/hermes/internal/ftindex"
	utils "github.com/realTristan/hermes/utils"
)

// SearchOneWord searches for a single query within the data using a full-text search approach.
// The search result is limited to the specified number of entries, and can optionally be filtered to only include exact matches.
// Parameters:
//   - query (string): The search query to use. This string will be searched for as a single word in any value associated with any key in each entry of the data.
//   - limit (int): The maximum number of search results to return. If the number of matching results exceeds this limit, the excess results will be ignored.
//   - strict (bool): If true, only exact matches will be returned. If false, partial matches will also be returned.
//
// Returns:
//   - []map[string]any: An array of maps representing the search results. Each map contains key-value pairs
//     from the entry in the data that matched the search query. If no results are found, an empty array is returned.
//   - error: An error object. If no error occurs, this will be nil.
//
// Note: The search is case-insensitive.
func (ft *FullText) SearchOneWord(sp SearchParams) ([]map[string]any, error) {
	// Lowercase the query, and remove any extra whitespace
	sp.Query = utils.NormalizeQuery(sp.Query)

	if err := validateSearch(sp.Query, sp.Limit); err != nil {
		return []map[string]any{}, err
	}

	// Lock the mutex
	ft.mutex.RLock()
	defer ft.mutex.RUnlock()

	return ft.searchOneWord(sp), nil
}

// searchOneWord searches for a single query within the data using a full-text search approach.
// The search result is limited to the specified number of entries, and can optionally be filtered to only include exact matches.
// Parameters:
//   - query (string): The search query to use. This string will be searched for as a single word in any value associated with any key in each entry of the data.
//   - limit (int): The maximum number of search results to return. If the number of matching results exceeds this limit, the excess results will be ignored.
//   - strict (bool): If true, only exact matches will be returned. If false, partial matches will also be returned.
//
// Returns:
//   - []map[string]any: An array of maps representing the search results. Each map contains key-value pairs
//     from the entry in the data that matched the search query. If no results are found, an empty array is returned.
//
// Note: The search is case-insensitive.
func (ft *FullText) searchOneWord(sp SearchParams) []map[string]any {
	if sp.Strict {
		return ft.entries(ftindex.SearchExact(ft.storage, sp.Query, sp.Limit))
	}

	return ft.entries(ftindex.SearchContaining(ft.storage, ft.words, sp.Query, sp.Limit))
}

// entries is a method of the FullText struct that returns the entries for a slice of indices.
//
// Parameters:
//   - indices ([]int): The indices of the entries.
//
// Returns:
//   - []map[string]any: The entries, in the same order as the indices.
func (ft *FullText) entries(indices []int) []map[string]any {
	var result []map[string]any = make([]map[string]any, len(indices))

	for i, index := range indices {
		result[i] = ft.data[index]
	}

	return result
}
