package hermes

import (
	"fmt"
	"maps"

	"github.com/realTristan/hermes/internal/ftindex"
)

// Initialize the full-text for the cache
// This method is thread-safe.
// If the full-text index is already initialized, an error is returned.
//
// Parameters:
//   - maxSize: the maximum number of words to store in the full-text index.
//   - maxBytes: the maximum size, in bytes, of the full-text index.
//   - minWordLength: the minimum length, in bytes, of the words in the full-text index.
//
// Returns:
//   - error: If the full-text is already initialized, or if a storage limit is reached.
func (c *Cache) FTInit(maxSize int, maxBytes int, minWordLength int) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.ft != nil {
		return errAlreadyInitialized
	}

	return c.ftInit(nil, newFullText(maxSize, maxBytes, minWordLength))
}

// Initialize the full-text index for the cache with a map.
// This method is thread-safe.
// If the full-text index is already initialized, an error is returned.
//
// Parameters:
//   - data: the data to initialize the full-text index with.
//   - maxSize: the maximum number of words to store in the full-text index.
//   - maxBytes: the maximum size, in bytes, of the full-text index.
//   - minWordLength: the minimum length, in bytes, of the words in the full-text index.
//
// Returns:
//   - error: If the full-text is already initialized, if a key is already in the cache, or if a storage limit is reached.
func (c *Cache) FTInitWithMap(data map[string]map[string]any, maxSize int, maxBytes int, minWordLength int) error {
	var entries map[string]map[string]any = make(map[string]map[string]any, len(data))

	// Copy the entries, because the full-text fields are replaced by their plain string value
	for key, value := range data {
		entries[key] = maps.Clone(value)
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.ft != nil {
		return errCacheAlreadyInitialized
	}

	return c.ftInit(entries, newFullText(maxSize, maxBytes, minWordLength))
}

// Initialize the full-text for the cache with a JSON file.
// This method is thread-safe.
// If the full-text index is already initialized, an error is returned.
//
// Parameters:
//   - file: the path to the JSON file to initialize the full-text index with.
//   - maxSize: the maximum number of words to store in the full-text index.
//   - maxBytes: the maximum size, in bytes, of the full-text index.
//   - minWordLength: the minimum length, in bytes, of the words in the full-text index.
//
// Returns:
//   - error: If the full-text is already initialized, if the file can't be read, if a key is already in the cache, or if a storage limit is reached.
func (c *Cache) FTInitWithJson(file string, maxSize int, maxBytes int, minWordLength int) error {
	if c.FTIsInitialized() {
		return errCacheAlreadyInitialized
	}

	// Read the file before locking the mutex, so that the cache can still be used in the meantime
	entries, err := ftindex.LoadObject(file)
	if err != nil {
		return err
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.ft != nil {
		return errCacheAlreadyInitialized
	}

	return c.ftInit(entries, newFullText(maxSize, maxBytes, minWordLength))
}

// ftInit is a method of the Cache struct that adds entries to the cache, and indexes all of the data.
// This method is not thread-safe, and should only be called from an exported function.
//
// Parameters:
//   - entries: The entries to add. The full-text fields are replaced by their plain string value.
//   - ft: The empty full-text index.
//
// Returns:
//   - error: If a key is already in the cache, or if a storage limit is reached. The cache doesn't change if there's an error.
func (c *Cache) ftInit(entries map[string]map[string]any, ft *FullText) error {
	merged, err := c.mergeEntries(entries)
	if err != nil {
		return err
	}

	if err := ft.insertAll(merged); err != nil {
		return err
	}

	c.data = merged
	c.size = len(merged)
	c.ft = ft

	return nil
}

// mergeEntries is a method of the Cache struct that returns a new map with the provided entries, and copies of the ones that are already in the cache.
// This method is not thread-safe, and should only be called from an exported function.
//
// Parameters:
//   - entries: The entries to add to the ones in the cache.
//
// Returns:
//   - map[string]map[string]any: All of the entries.
//   - error: If a key is already in the cache.
func (c *Cache) mergeEntries(entries map[string]map[string]any) (map[string]map[string]any, error) {
	var merged map[string]map[string]any = make(map[string]map[string]any, len(c.data)+len(entries))
	maps.Copy(merged, entries)

	for key, value := range c.data {
		if _, ok := merged[key]; ok {
			return nil, fmt.Errorf("key %s already exists in cache", key)
		}

		merged[key] = maps.Clone(value)
	}

	return merged, nil
}
