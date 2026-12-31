package nocache

import (
	"errors"
	"strings"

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

	switch {
	case len(sp.Query) == 0:
		return []map[string]any{}, errors.New("invalid query")
	case sp.Limit < 1:
		return []map[string]any{}, errors.New("invalid limit")
	}

	// Lock the mutex
	ft.mutex.RLock()
	defer ft.mutex.RUnlock()

	// Perform the search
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
	for _, index := range ft.candidates(words) {
		if len(result) >= sp.Limit {
			break
		}
		var item map[string]any = ft.data[index]
		for _, value := range item {
			if v, ok := value.(string); ok && utils.ContainsPhrase(v, sp.Query) {
				result = append(result, item)
				break
			}
		}
	}

	// Return the result
	return result
}

// candidates is a method of the FullText struct that returns the indices of the entries that could contain a query.
// It uses the query word with the least amount of entries.
//
// Parameters:
//   - words ([]string): The query, split into at least two words.
//
// Returns:
//   - []int: The indices, in ascending order. This slice must not be modified.
func (ft *FullText) candidates(words []string) []int {
	var (
		smallest []int
		found    bool
	)

	// Don't include the last word from the query, because it might not be a full word
	for i, word := range words[:len(words)-1] {
		for _, w := range utils.Words(word, ft.minWordLength) {
			var indices []int
			switch v := ft.storage[w].(type) {
			case int:
				indices = []int{v}
			case []int:
				indices = v
			default:
				if i == 0 {
					return nil
				}
				continue
			}
			if !found || len(indices) < len(smallest) {
				smallest, found = indices, true
			}
		}
	}

	// If none of the words are in the storage, for example because they're
	// shorter than the min word length, then every entry has to be checked
	if !found {
		var indices []int = make([]int, len(ft.data))
		for i := range indices {
			indices[i] = i
		}
		return indices
	}
	return smallest
}
