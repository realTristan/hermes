package ftindex

import (
	utils "github.com/realTristan/hermes/utils"
)

// SearchContaining is a function that finds the entries with a word that contains the query.
// Parameters:
//   - storage (map[string]any): The storage to search in.
//   - words ([]string): The words in the storage, in the order to search them in.
//   - query (string): The normalized query.
//   - limit (int): The maximum amount of entries to return.
//
// Returns:
//   - []int: The indices of the entries, without duplicates.
func SearchContaining(storage map[string]any, words []string, query string, limit int) []int {
	var results *results = newResults(limit)

	for _, word := range words {
		if results.isFull() {
			break
		}

		if utils.Contains(word, query) {
			results.addValue(storage[word])
		}
	}

	return results.indices
}

// SearchExact is a function that finds the entries with a word that is the same as the query.
// Parameters:
//   - storage (map[string]any): The storage to search in.
//   - query (string): The normalized query.
//   - limit (int): The maximum amount of entries to return.
//
// Returns:
//   - []int: The indices of the entries. This slice must not be modified.
func SearchExact(storage map[string]any, query string, limit int) []int {
	var indices []int = toSlice(storage[query])

	return indices[:min(len(indices), limit)]
}

// results collects the indices that a search found.
type results struct {
	indices []int
	added   map[int]struct{}
	limit   int
}

// newResults creates an empty results struct.
func newResults(limit int) *results {
	return &results{
		added: make(map[int]struct{}),
		limit: limit,
	}
}

// isFull checks if the limit has been reached.
func (r *results) isFull() bool {
	return len(r.indices) >= r.limit
}

// add adds an index, unless it was already added.
func (r *results) add(index int) {
	if _, ok := r.added[index]; ok {
		return
	}

	r.indices = append(r.indices, index)
	r.added[index] = struct{}{}
}

// addValue adds the indices of a value from the storage until the limit is reached.
func (r *results) addValue(value any) {
	switch v := value.(type) {
	case int:
		r.add(v)

	case []int:
		for _, index := range v {
			if r.isFull() {
				return
			}

			r.add(index)
		}
	}
}
