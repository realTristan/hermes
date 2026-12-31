// Package ftindex contains the parts of the full-text index that
// are the same with and without a cache.
//
// A storage maps each word to the indices of the entries that contain it. The
// value is an int if there is only one entry, and an ascending []int otherwise.
package ftindex

import (
	utils "github.com/realTristan/hermes/utils"
)

// AddIndex is a function that adds the index of an entry to a value from the storage.
// Parameters:
//   - value (any): The current value, or nil if the word isn't in the storage.
//   - index (int): The index to add. It can't be lower than the ones that are already in the value.
//
// Returns:
//   - any: The new value.
//   - bool: false if the value already had the index.
func AddIndex(value any, index int) (any, bool) {
	switch v := value.(type) {
	case int:
		if v == index {
			return value, false
		}

		return []int{v, index}, true

	case []int:
		// The indices are ascending, so if it's already there then it's the last one
		var last int = v[len(v)-1]
		if last == index {
			return value, false
		}

		return append(v, index), true
	}

	return index, true
}

// Candidates is a function that finds the entries that could contain a query. It uses
// the query word with the least amount of entries.
// Parameters:
//   - storage (map[string]any): The storage to search in.
//   - queryWords ([]string): The query, split into at least two words.
//   - minWordLength (int): The minimum length, in bytes, of the words in the storage.
//
// Returns:
//   - []int: The indices, in ascending order. This slice must not be modified.
//   - bool: false if none of the words are in the storage, for example because they're shorter
//     than the min word length. Every entry has to be checked if that's the case.
func Candidates(storage map[string]any, queryWords []string, minWordLength int) ([]int, bool) {
	var (
		smallest []int
		found    bool
	)

	// Don't include the last word from the query, because it might not be a full word
	var fullWords []string = queryWords[:len(queryWords)-1]

	for i, queryWord := range fullWords {
		for _, word := range utils.Words(queryWord, minWordLength) {
			var indices []int = toSlice(storage[word])

			// The first word has to be in the storage
			if indices == nil && i == 0 {
				return nil, true
			}

			if indices == nil {
				continue
			}

			if !found || len(indices) < len(smallest) {
				smallest = indices
				found = true
			}
		}
	}

	return smallest, found
}

// toSlice returns the indices of a value from the storage, or nil if there are none.
func toSlice(value any) []int {
	switch v := value.(type) {
	case int:
		return []int{v}
	case []int:
		return v
	}

	return nil
}
