package nocache

import (
	"maps"
	"slices"

	"github.com/realTristan/hermes/internal/ftindex"
	utils "github.com/realTristan/hermes/utils"
)

// Insert data into the full-text cache.
// This function is not thread-safe, and should only be called from
// an exported function.
func (ft *FullText) insert(data []map[string]any) {
	ft.data = make([]map[string]any, len(data))

	for i, item := range data {
		// Copy the item, because the full-text fields get replaced by their plain string values
		ft.data[i] = maps.Clone(item)
		ft.insertFields(i, ft.data[i])
	}
}

// insertFields adds the full-text fields of an item to the storage, and replaces them by their plain string values.
// This function is not thread-safe, and should only be called from
// an exported function.
func (ft *FullText) insertFields(index int, item map[string]any) {
	// The keys are sorted so that searches return the results in the same order every time
	for _, key := range slices.Sorted(maps.Keys(item)) {
		value, ok := ftindex.ValueFromMap(item[key])
		if !ok {
			continue
		}

		item[key] = value

		for _, word := range utils.Words(value, ft.minWordLength) {
			ft.insertWord(index, word)
		}
	}
}

// insertWord adds a word of an item to the storage.
// This function is not thread-safe, and should only be called from
// an exported function.
func (ft *FullText) insertWord(index int, word string) {
	current, exists := ft.storage[word]
	if !exists {
		ft.words = append(ft.words, word)
	}

	if updated, changed := ftindex.AddIndex(current, index); changed {
		ft.storage[word] = updated
	}
}
