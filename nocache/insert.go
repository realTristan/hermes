package nocache

import (
	"maps"
	"slices"

	utils "github.com/realTristan/hermes/utils"
)

// Insert data into the full-text cache.
// This function is not thread-safe, and should only be called from
// an exported function.
func (ft *FullText) insert(data []map[string]any) {
	ft.data = make([]map[string]any, len(data))

	// Loop through the data
	for i, item := range data {
		// Copy the item, because the full-text fields get replaced by their plain string values
		item = maps.Clone(item)
		ft.data[i] = item

		// Loop through the map. The keys are sorted so that searches
		// return the results in the same order every time.
		for _, key := range slices.Sorted(maps.Keys(item)) {
			value, ok := wftGetValueFromMap(item[key])
			if !ok {
				continue
			}
			item[key] = value

			// Add the words to the storage
			for _, word := range utils.Words(value, ft.minWordLength) {
				switch v := ft.storage[word].(type) {
				case nil:
					ft.storage[word] = i
					ft.words = append(ft.words, word)
				case int:
					if v != i {
						ft.storage[word] = []int{v, i}
					}
				case []int:
					// The indices are in ascending order, so if this one
					// is already in the slice then it's the last value
					if v[len(v)-1] != i {
						ft.storage[word] = append(v, i)
					}
				}
			}
		}
	}
}
