package hermes

import (
	"errors"
	"strings"

	utils "github.com/realTristan/hermes/utils"
)

// Search is a method of the Cache struct that searches for a query by splitting the query into separate words and returning the search results.
// Parameters:
//   - c (c *Cache): A pointer to the Cache struct
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - []map[string]any: A slice of maps containing the search results.
//   - error: An error if the query or limit is invalid, or if the full-text is not initialized.
//
// If the query has more than one word, then the results are the entries that have a value containing the entire query.
// The first word of the query has to be a full word. The strict parameter only applies to queries with a single word.
//
// The returned maps are the ones stored in the cache. They must not be modified.
func (c *Cache) Search(sp SearchParams) ([]map[string]any, error) {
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

	// Check if the FT index is initialized
	if c.ft == nil {
		return []map[string]any{}, errors.New("full-text not initialized")
	}

	// Search for the query
	return c.search(sp), nil
}

// search is a method of the Cache struct that searches for a query by splitting the query into separate words and returning the search results.
// Parameters:
//   - c (c *Cache): A pointer to the Cache struct
//   - sp (SearchParams): A SearchParams struct containing the search parameters.
//
// Returns:
//   - []map[string]any: A slice of maps containing the search results.
func (c *Cache) search(sp SearchParams) []map[string]any {
	// If there's only one word, search for the words containing it
	var words []string = strings.Split(sp.Query, " ")
	if len(words) == 1 {
		return c.searchOneWord(sp)
	}

	// Check which of the entries contain the query
	var result []map[string]any = []map[string]any{}
	for _, index := range c.ft.candidates(words) {
		if len(result) >= sp.Limit {
			break
		}
		var item map[string]any = c.data[c.ft.indices[index]]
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
		return ft.sortedIndices()
	}
	return smallest
}
