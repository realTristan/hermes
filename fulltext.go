package hermes

import (
	"maps"
	"slices"

	"github.com/realTristan/hermes/internal/ftindex"
	utils "github.com/realTristan/hermes/utils"
)

// FullText is a struct that represents a full-text index for a cache of data.
// The index is used to enable full-text search on the data in the cache.
//
// Fields:
//   - words (*ftindex.Index): Maps each word to the ids of the records that contain it.
//   - records (recordList): The cache entries that have full-text fields.
//   - lastIndex (int): The last index that was assigned to a cache key.
//   - limits (limits): The maximum size of the index.
type FullText struct {
	words     *ftindex.Index
	records   recordList
	lastIndex int
	limits    limits
}

// newFullText is a function that creates an empty FullText object.
// Parameters:
//   - maxSize (int): The maximum number of words to store. There is no limit if this is less than one.
//   - maxBytes (int): The maximum number of bytes to store. There is no limit if this is less than one.
//   - minWordLength (int): The minimum length of the words to store, in bytes.
//
// Returns:
//   - (*FullText): A pointer to the newly created FullText object.
func newFullText(maxSize int, maxBytes int, minWordLength int) *FullText {
	return &FullText{
		words:   ftindex.New(minWordLength),
		records: newRecordList(0),
		limits:  newLimits(maxSize, maxBytes),
	}
}

// clean is a method of the FullText struct that removes everything from the index. The settings stay the same.
func (ft *FullText) clean() {
	*ft = *newFullText(ft.limits.maxSize, ft.limits.maxBytes, ft.words.MinWordLength())
}

// insertAll is a method of the FullText struct that indexes all of the provided entries.
//
// Parameters:
//   - data: The cache entries. The full-text fields are replaced by their plain string value.
//
// Returns:
//   - An error if a storage limit is reached.
func (ft *FullText) insertAll(data map[string]map[string]any) error {
	// The keys are sorted so that searches return the results in the same order every time
	for _, key := range slices.Sorted(maps.Keys(data)) {
		if err := ft.insert(key, data[key]); err != nil {
			return err
		}
	}

	ft.compact()

	return nil
}

// insert is a method of the FullText struct that indexes the full-text fields of a cache entry.
//
// Parameters:
//   - key: The key of the cache entry.
//   - value: The cache entry. The full-text fields are replaced by their plain string value.
//
// Returns:
//   - An error if a storage limit is reached. Some of the words could have been inserted if that's the case.
func (ft *FullText) insert(key string, value map[string]any) error {
	var fields []string = ftindex.TakeFields(value, wftGetValue)
	if len(fields) == 0 {
		return nil
	}

	return ft.insertRecord(record{
		key:    key,
		value:  value,
		fields: ft.records.shareFields(fields),
	})
}

// insertRecord is a method of the FullText struct that assigns the next index to a record, and inserts its words.
func (ft *FullText) insertRecord(item record) error {
	ft.lastIndex++
	item.index = ft.lastIndex

	var id uint32 = ft.records.add(item)

	for _, field := range item.fields {
		// This is always a string, unless someone modified the entry
		text, _ := item.value[field].(string)

		for _, word := range utils.Words(text, ft.words.MinWordLength()) {
			if err := ft.insertWord(id, word); err != nil {
				return err
			}
		}
	}

	return nil
}

// insertWord is a method of the FullText struct that adds the id of a record to a word.
func (ft *FullText) insertWord(id uint32, word string) error {
	if err := ft.checkMaxSize(word); err != nil {
		return err
	}

	if err := ft.words.Add(id, word); err != nil {
		return err
	}

	return ft.checkMaxBytes(word)
}

// delete is a method of the FullText struct that removes a cache key from the index.
func (ft *FullText) delete(key string) {
	id, ok := ft.records.find(key)
	if !ok {
		return
	}

	ft.words.Remove(id)
	ft.records.delete(id)

	if ft.records.hasTooManyDeleted() {
		ft.compact()
	}
}

// compact is a method of the FullText struct that moves the index to slices that are exactly as big as they
// need to be, without the deleted records. The indices that are assigned to the cache keys don't change.
func (ft *FullText) compact() {
	var newIDs []uint32 = ft.records.compact()
	ft.words.Compact(newIDs)
}

// rebuild is a method of the FullText struct that indexes all of the records again with another minimum word length.
//
// Parameters:
//   - minWordLength (int): The minimum length of the words to store, in bytes.
//
// Returns:
//   - *FullText: The new full-text index. This one doesn't change.
//   - error: An error if a storage limit is reached.
func (ft *FullText) rebuild(minWordLength int) (*FullText, error) {
	var rebuilt *FullText = newFullText(ft.limits.maxSize, ft.limits.maxBytes, minWordLength)

	for _, item := range ft.records.items {
		if item.isDeleted() {
			continue
		}

		if err := rebuilt.insertRecord(item); err != nil {
			return nil, err
		}
	}

	rebuilt.compact()

	return rebuilt, nil
}

// sequenceIndices is a method of the FullText struct that assigns new indices to all of the cache keys, starting from 0.
func (ft *FullText) sequenceIndices() {
	ft.compact()

	for i := range ft.records.items {
		ft.records.items[i].index = i
	}

	ft.lastIndex = ft.records.length
}

// copyStorage is a method of the FullText struct that returns a map with all of the words.
//
// Returns:
//   - map[string]any: Each word, and the indices of the cache keys that contain it. The value is an int if there is only one, and a []int otherwise.
func (ft *FullText) copyStorage() map[string]any {
	var storage map[string]any = make(map[string]any, ft.words.Len())

	for word, ids := range ft.words.All() {
		if len(ids) == 1 {
			storage[string(word)] = ft.indexOf(ids[0])
		} else {
			storage[string(word)] = ft.indicesOf(ids)
		}
	}

	return storage
}

// copyIndices is a method of the FullText struct that returns a map with the index of each cache key.
func (ft *FullText) copyIndices() map[int]string {
	var indices map[int]string = make(map[int]string, ft.records.length)

	for _, item := range ft.records.items {
		if !item.isDeleted() {
			indices[item.index] = item.key
		}
	}

	return indices
}

// indexOf is a method of the FullText struct that returns the index that was assigned to a record.
func (ft *FullText) indexOf(id uint32) int {
	return ft.records.items[id].index
}

// indicesOf is a method of the FullText struct that returns the indices that were assigned to multiple records.
func (ft *FullText) indicesOf(ids []uint32) []int {
	var indices []int = make([]int, len(ids))

	for i, id := range ids {
		indices[i] = ft.indexOf(id)
	}

	return indices
}
