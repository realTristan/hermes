package nocache

import (
	"maps"
	"slices"

	"github.com/realTristan/hermes/internal/ftindex"
)

// InitWithMapSlice initializes a new FullText struct with the given data and builds an index for full-text search.
// The provided data doesn't change.
// Parameters:
//   - data ([]map[string]any): A slice of maps, where each map represents an item and contains key-value pairs for the item's attributes.
//   - minWordLength (int): The minimum length, in bytes, for a word to be indexed.
//
// Returns:
//   - *FullText: A pointer to a FullText object.
//   - error: An error object. If no error occurs, this will be nil.
func InitWithMapSlice(data []map[string]any, minWordLength int) (*FullText, error) {
	var items []map[string]any = make([]map[string]any, len(data))

	for i, item := range data {
		items[i] = maps.Clone(item)
	}

	return newFullText(items, minWordLength)
}

// InitWithJson initializes a FullText object with the data in a json file and builds an index for full-text search.
// Parameters:
//   - file (string): The path to the json file. It has to be an array of objects.
//   - minWordLength (int): The minimum length, in bytes, for a word to be indexed.
//
// Returns:
//   - *FullText: A pointer to a FullText object.
//   - error: An error object. If no error occurs, this will be nil.
func InitWithJson(file string, minWordLength int) (*FullText, error) {
	items, err := ftindex.LoadArray(file)
	if err != nil {
		return nil, err
	}

	return newFullText(items, minWordLength)
}

// newFullText creates a FullText object that uses the provided items. The full-text
// fields in the items are replaced by plain strings.
func newFullText(items []map[string]any, minWordLength int) (*FullText, error) {
	var index *ftindex.Index = ftindex.New(minWordLength)

	for i, item := range items {
		if err := indexItem(index, uint32(i), item); err != nil {
			return nil, err
		}
	}

	index.Compact(nil)

	return &FullText{
		index: index,
		store: itemStore{items: slices.Clip(items)},
	}, nil
}

// indexItem adds the full-text fields of an item to the index, and replaces them by plain strings.
func indexItem(index *ftindex.Index, id uint32, item map[string]any) error {
	for _, field := range ftindex.TakeFields(item, ftindex.Value) {
		if err := index.AddText(id, item[field].(string)); err != nil {
			return err
		}
	}

	return nil
}
