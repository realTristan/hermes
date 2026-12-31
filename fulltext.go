package hermes

import (
	"maps"
	"slices"

	utils "github.com/realTristan/hermes/utils"
)

// FullText is a struct that represents a full-text index for a cache of data.
// The index is used to enable full-text search on the data in the cache.
//
// Fields:
//   - storage (map[string]any): Maps each word to the indices of the cache entries that contain it. The value is an int if there is only one entry, and a []int otherwise.
//   - words ([]string): The words in the storage, in the order they were inserted. Iterating over this is faster than iterating over the storage map, and keeps the search results in a stable order.
//   - indices (map[int]string): Maps each index to its cache key.
//   - keys (map[string]int): Maps each cache key to its index.
//   - fields (map[string][]string): Maps each cache key to the names of its full-text fields. Used for re-indexing the data.
//   - index (int): The last index that was assigned to a cache key.
//   - maxSize (int): The maximum number of words that can be stored in the full-text index. There is no limit if this is less than one.
//   - maxBytes (int): The maximum size of the full-text index, in bytes. There is no limit if this is less than one.
//   - minWordLength (int): The minimum length of a word that can be stored in the full-text index, in bytes.
type FullText struct {
	storage       map[string]any
	words         []string
	indices       map[int]string
	keys          map[string]int
	fields        map[string][]string
	index         int
	maxSize       int
	maxBytes      int
	minWordLength int
}

// newFullText is a function that creates an empty FullText object.
// Parameters:
//   - maxSize (int): The maximum number of words to store.
//   - maxBytes (int): The maximum number of bytes to store.
//   - minWordLength (int): The minimum word length to store.
//
// Returns:
//   - (*FullText): A pointer to the newly created FullText object.
func newFullText(maxSize int, maxBytes int, minWordLength int) *FullText {
	return &FullText{
		storage:       make(map[string]any),
		indices:       make(map[int]string),
		keys:          make(map[string]int),
		fields:        make(map[string][]string),
		maxSize:       maxSize,
		maxBytes:      maxBytes,
		minWordLength: minWordLength,
	}
}

// FTIsInitialized is a method of the Cache struct that returns a boolean value indicating whether the full-text index is initialized.
// If the full-text index is initialized, this method returns true. Otherwise, it returns false.
// This method is thread-safe.
//
// Parameters:
//   - None
//
// Returns:
//   - bool: A boolean value indicating whether the full-text index is initialized. If the full-text index is initialized, this method returns true. Otherwise, it returns false.
func (c *Cache) FTIsInitialized() bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return c.ft != nil
}

// FTSetMaxBytes is a method of the Cache struct that sets the maximum size of the full-text index in bytes.
// If the full-text index is not initialized, this method returns an error.
// If the current size of the full-text index is greater than the new maximum size, this method returns an error.
// Otherwise, the maximum size of the full-text index is set to the specified value, and this method returns nil.
// This method is thread-safe.
//
// Parameters:
//   - maxBytes (int): An integer that represents the new maximum size of the full-text index, in bytes.
//
// Returns:
//   - error: An error object. If no error occurs, this will be nil.
func (c *Cache) FTSetMaxBytes(maxBytes int) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Check if the ft is initialized
	if c.ft == nil {
		return errLimitsNotInitialized
	}

	// Check if the current size of the storage is the same as the new max size
	if c.ft.maxBytes == maxBytes {
		return nil
	}

	// Check if the current size of the storage is greater than the new max size
	size, err := utils.Size(c.ft.storage)
	if err != nil {
		return err
	}

	if maxBytes > 0 && size > maxBytes {
		return errStorageTooBig
	}

	// Set the maxBytes field
	c.ft.maxBytes = maxBytes

	// Return no error
	return nil
}

// FTSetMaxSize is a method of the Cache struct that sets the maximum number of words in the full-text index.
// If the full-text index is not initialized, this method returns an error.
// If the current size of the full-text index is greater than the new maximum size, this method returns an error.
// Otherwise, the maximum number of words in the full-text index is set to the specified value, and this method returns nil.
// This method is thread-safe.
//
// Parameters:
//   - maxSize (int): An integer that represents the new maximum number of words in the full-text index.
//
// Returns:
//   - error: An error object. If no error occurs, this will be nil.
func (c *Cache) FTSetMaxSize(maxSize int) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Check if the ft is initialized
	if c.ft == nil {
		return errLimitsNotInitialized
	}

	// Check if the current size of the storage is the same as the new max size
	if maxSize == c.ft.maxSize {
		return nil
	}

	// Check if the current size of the storage is greater than the new max size
	if maxSize > 0 && len(c.ft.storage) > maxSize {
		return errStorageTooBig
	}

	// Set the maxSize field
	c.ft.maxSize = maxSize

	// Return no error
	return nil
}

// FTSetMinWordLength is a method of the Cache struct that sets the minimum word length for the full-text search.
// Parameters:
//   - minWordLength (int): An integer representing the minimum word length.
//
// Returns:
//   - error: An error if the full-text search is not initialized, or if a storage limit is reached because of the shorter words that now have to be stored. The full-text index doesn't change if there's an error.
func (c *Cache) FTSetMinWordLength(minWordLength int) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Check if the ft is initialized
	if c.ft == nil {
		return errLimitsNotInitialized
	}

	// If they're the same
	if minWordLength == c.ft.minWordLength {
		return nil
	}

	// Rebuild the index using the new min word length
	ft, err := c.rebuildFullText(minWordLength)
	if err != nil {
		return err
	}

	c.ft = ft

	// Return no error
	return nil
}

// rebuildFullText is a method of the Cache struct that indexes the full-text fields of all the entries again.
// This function is not thread-safe, and should only be called from an exported function.
//
// Parameters:
//   - minWordLength (int): The minimum word length to use for the new index.
//
// Returns:
//   - *FullText: The new full-text index. The one that the cache is using doesn't change.
//   - error: An error if a storage limit is reached.
func (c *Cache) rebuildFullText(minWordLength int) (*FullText, error) {
	var (
		ft *FullText    = newFullText(c.ft.maxSize, c.ft.maxBytes, minWordLength)
		ts *TempStorage = NewTempStorage(ft)
	)

	for _, index := range c.ft.sortedIndices() {
		var key string = c.ft.indices[index]
		if err := c.reinsertFields(ts, ft, key); err != nil {
			return nil, err
		}
	}

	ts.updateFullText(ft)
	ft.fields = c.ft.fields

	return ft, nil
}

// reinsertFields is a method of the Cache struct that inserts the full-text fields of an entry into a new index.
// The fields are already plain strings by now, so the stored field names are used to find them.
// This function is not thread-safe, and should only be called from an exported function.
//
// Parameters:
//   - ts (*TempStorage): The temp storage to insert the words into.
//   - ft (*FullText): The new full-text index.
//   - key (string): The key of the entry.
//
// Returns:
//   - error: An error if a storage limit is reached.
func (c *Cache) reinsertFields(ts *TempStorage, ft *FullText, key string) error {
	for _, field := range c.ft.fields[key] {
		value, ok := c.data[key][field].(string)
		if !ok {
			continue
		}

		if err := ts.insert(ft, key, value); err != nil {
			return err
		}
	}

	return nil
}

// sortedIndices is a method of the FullText struct that returns the indices of all the entries, in ascending order.
// This function is not thread-safe, and should only be called from an exported function.
func (ft *FullText) sortedIndices() []int {
	return slices.Sorted(maps.Keys(ft.indices))
}

// copyStorage is a method of the FullText struct that returns a deep copy of the storage map.
// This function is not thread-safe, and should only be called from an exported function.
func (ft *FullText) copyStorage() map[string]any {
	var storage map[string]any = make(map[string]any, len(ft.storage))
	for word, data := range ft.storage {
		if indices, ok := data.([]int); ok {
			data = slices.Clone(indices)
		}

		storage[word] = data
	}

	return storage
}

// FTStorage is a method of the Cache struct that returns a copy of the full-text index storage map.
// If the full-text index is not initialized, this method returns an error.
// Otherwise, a copy of the full-text index storage map is returned, and this method returns nil.
// This method is thread-safe.
//
// Returns:
//   - map[string]any: A copy of the full-text index storage map. Each value is either an int or a []int.
//   - error: An error object. If no error occurs, this will be nil.
func (c *Cache) FTStorage() (map[string]any, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	// Check if the ft is initialized
	if c.ft == nil {
		return nil, errStorageNotInitialized
	}

	// Return a copy of the storage map
	return c.ft.copyStorage(), nil
}

// FTStorageSize is a method of the Cache struct that returns the size of the full-text index storage in bytes.
// If the full-text index is not initialized, this method returns an error.
// Otherwise, the size of the full-text index storage is returned as an integer, and this method returns nil.
// This method is thread-safe.
//
// Returns:
//   - int: An integer that represents the size of the full-text index storage in bytes.
//   - error: An error object. If no error occurs, this will be nil.
func (c *Cache) FTStorageSize() (int, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	// Check if the ft is initialized
	if c.ft == nil {
		return -1, errLimitsNotInitialized
	}

	// Return the size of the storage map
	return utils.Size(c.ft.storage)
}

// FTStorageLength is a method of the Cache struct that returns the number of words in the full-text index storage.
// If the full-text index is not initialized, this method returns an error.
// Otherwise, the number of words in the full-text index storage is returned as an integer, and this method returns nil.
// This method is thread-safe.
//
// Returns:
//   - int: An integer that represents the number of words in the full-text index storage.
//   - error: An error object. If no error occurs, this will be nil.
func (c *Cache) FTStorageLength() (int, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	// Check if the ft is initialized
	if c.ft == nil {
		return -1, errLimitsNotInitialized
	}

	// Return the size of the storage map
	return len(c.ft.storage), nil
}
