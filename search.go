package hermes

import (
	"strings"

	"github.com/realTristan/hermes/internal/ftindex"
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

	if err := sp.validate(); err != nil {
		return []map[string]any{}, err
	}

	// Lock the mutex
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	// Check if the full-text is initialized
	if c.ft == nil {
		return []map[string]any{}, errSearchNotInitialized
	}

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

	for _, i := range c.ft.candidates(words) {
		if len(result) >= sp.Limit {
			break
		}

		var item map[string]any = c.data[c.ft.indices[i]]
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
		return ft.sortedIndices()
	}

	return indices
}
