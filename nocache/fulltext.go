// Package nocache is a full-text search index for data that doesn't change. It uses
// less memory than a cache, because the data is stored in a slice instead of a map.
package nocache

import "github.com/realTristan/hermes/internal/ftindex"

// FullText is a struct that represents a full text search index. It never changes once it's created, so
// it can be used by multiple goroutines at the same time. It has the following fields:
//   - index (*ftindex.Index): Maps the words to the positions of the items in the data that contain them.
//   - store (itemStore): The items in the data. The full-text fields are plain strings.
type FullText struct {
	index *ftindex.Index
	store itemStore
}

// itemStore is a struct that lets the index get the items from the data.
type itemStore struct {
	items []map[string]any
}

// Entry returns the item at a position.
func (s *itemStore) Entry(id uint32) map[string]any {
	return s.items[id]
}

// Entries returns the items that belong to a slice of ids, in the same order.
func (s *itemStore) Entries(ids []uint32) []map[string]any {
	var entries []map[string]any = make([]map[string]any, len(ids))

	for i, id := range ids {
		entries[i] = s.items[id]
	}

	return entries
}

// IDs returns the positions of all the items.
func (s *itemStore) IDs() []uint32 {
	var ids []uint32 = make([]uint32, len(s.items))

	for i := range ids {
		ids[i] = uint32(i)
	}

	return ids
}
