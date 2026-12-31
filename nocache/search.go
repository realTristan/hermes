package nocache

import (
	"strings"

	"github.com/realTristan/hermes/internal/ftindex"
	utils "github.com/realTristan/hermes/utils"
)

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
// If the query has more than one word, then the results are the entries that have a value containing the entire query.
// The first word of the query has to be a full word. The strict parameter only applies to queries with a single word.
//
// The returned maps are the ones stored in the index. They must not be modified.
func (ft *FullText) Search(sp SearchParams) ([]map[string]any, error) {
	// Lowercase the query, and remove any extra whitespace
	sp.Query = utils.NormalizeQuery(sp.Query)

	if err := validateSearch(sp.Query, sp.Limit); err != nil {
		return []map[string]any{}, err
	}

	// Lock the mutex
	ft.mutex.RLock()
	defer ft.mutex.RUnlock()

	return ft.search(sp), nil
}

// search searches for all occurrences of the given query string in the FullText object's data.
// The search result is limited to the specified number of entries.
// Parameters:
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - []map[string]any: A slice of maps where each map represents a data record that matches the given query.
//     The keys of the map correspond to the column names of the data that were searched and returned in the result.
func (ft *FullText) search(sp SearchParams) []map[string]any {
	// If there's only one word, search for the words containing it
	var words []string = strings.Split(sp.Query, " ")
	if len(words) == 1 {
		return ft.searchOneWord(sp)
	}

	// Check which of the entries contain the query
	var result []map[string]any = []map[string]any{}

	for _, i := range ft.candidates(words) {
		if len(result) >= sp.Limit {
			break
		}

		var item map[string]any = ft.data[i]
		if ftindex.HasPhrase(item, sp.Query) {
			result = append(result, item)
		}
	}

	return result
}

// candidates is a method of the FullText struct that returns the indices of the entries that could contain a query.
// If the storage can't be used to find them, then it returns all of the entries.
//
// Parameters:
//   - words ([]string): The query, split into at least two words.
//
// Returns:
//   - []int: The indices, in ascending order. This slice must not be modified.
func (ft *FullText) candidates(words []string) []int {
	indices, found := ftindex.Candidates(ft.storage, words, ft.minWordLength)
	if !found {
		return ft.allIndices()
	}

	return indices
}

// allIndices is a method of the FullText struct that returns the indices of all the entries, in ascending order.
func (ft *FullText) allIndices() []int {
	var indices []int = make([]int, len(ft.data))

	for i := range indices {
		indices[i] = i
	}

	return indices
}
