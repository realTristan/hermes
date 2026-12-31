package hermes

import (
	"fmt"
	"maps"
	"slices"
	"sync"

	utils "github.com/realTristan/hermes/utils"
)

// InitCache is a function that initializes a new Cache struct and returns a pointer to it.
//
// Returns:
//   - A pointer to a new Cache struct.
func InitCache() *Cache {
	return &Cache{
		data:  make(map[string]map[string]any),
		mutex: &sync.RWMutex{},
		ft:    nil,
	}
}

// Initialize the full-text for the cache
// This method is thread-safe.
// If the full-text index is already initialized, an error is returned.
//
// Parameters:
// - maxSize: the maximum number of words to store in the full-text index.
// - maxBytes: the maximum size, in bytes, of the full-text index.
//
// Returns:
// - error: If the full-text is already initialized.
func (c *Cache) FTInit(maxSize int, maxBytes int, minWordLength int) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Verify that the ft has already been initialized
	if c.ft != nil {
		return errAlreadyInitialized
	}

	// Initialize the FT
	return c.ftInit(maxSize, maxBytes, minWordLength)
}

// Initialize the full-text for the cache.
// This method is not thread-safe, and should only be called from an exported function.
//
// Parameters:
// - maxSize: the maximum number of words to store in the full-text index.
// - maxBytes: the maximum size, in bytes, of the full-text index.
//
// Returns:
// - error: From full-text cache insertion.
func (c *Cache) ftInit(maxSize int, maxBytes int, minWordLength int) error {
	// Initialize the FT struct
	var ft *FullText = newFullText(maxSize, maxBytes, minWordLength)

	// Load the cache data
	var data map[string]map[string]any = maps.Clone(c.data)
	if err := ft.insert(data); err != nil {
		return err
	}

	// Update the cache data and full-text
	c.data = data
	c.ft = ft

	// Return no error
	return nil
}

// Initialize the full-text index for the cache with a map.
// This method is thread-safe.
// If the full-text index is already initialized, an error is returned.
//
// Parameters:
// - data: the data to initialize the full-text index with.
// - maxSize: the maximum number of words to store in the full-text index.
// - maxBytes: the maximum size, in bytes, of the full-text index.
//
// Returns:
// - error: If the full-text is already initialized.
func (c *Cache) FTInitWithMap(data map[string]map[string]any, maxSize int, maxBytes int, minWordLength int) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Verify that the cache is already initialized
	if c.ft != nil {
		return errCacheAlreadyInitialized
	}

	// Initialize the FT cache
	return c.ftInitWithMap(data, maxSize, maxBytes, minWordLength)
}

// Initialize the full-text for the cache with a map.
// This method is not thread-safe, and should only be called from an exported function.
//
// Parameters:
// - data: the data to initialize the full-text index with.
// - maxSize: the maximum number of words to store in the full-text index.
// - maxBytes: the maximum size, in bytes, of the full-text index.
//
// Returns:
// - error
func (c *Cache) ftInitWithMap(data map[string]map[string]any, maxSize int, maxBytes int, minWordLength int) error {
	// Initialize the FT struct
	var ft *FullText = newFullText(maxSize, maxBytes, minWordLength)

	// Merge the provided data with the data that's already in the cache
	merged, err := c.mergeData(data)
	if err != nil {
		return err
	}

	// Insert the data into the ft storage
	if err := ft.insert(merged); err != nil {
		return err
	}

	// Update the cache variables
	c.data = merged
	c.ft = ft

	// Return no error
	return nil
}

// mergeData is a method of the Cache struct that returns a new map with the provided data and the data that's already in the cache.
// This method is not thread-safe, and should only be called from an exported function.
//
// Parameters:
// - data: the data to add to the data in the cache.
//
// Returns:
// - map[string]map[string]any: The merged data.
// - error: If a key is already in the cache.
func (c *Cache) mergeData(data map[string]map[string]any) (map[string]map[string]any, error) {
	var merged map[string]map[string]any = make(map[string]map[string]any, len(c.data)+len(data))
	maps.Copy(merged, data)

	for key, value := range c.data {
		if _, ok := data[key]; ok {
			return nil, fmt.Errorf("key %s already exists in cache", key)
		}

		merged[key] = value
	}

	return merged, nil
}

// Initialize the full-text for the cache with a JSON file.
// This method is thread-safe.
// If the full-text index is already initialized, an error is returned.
//
// Parameters:
// - file: the path to the JSON file to initialize the full-text index with.
// - maxSize: the maximum number of words to store in the full-text index.
// - maxBytes: the maximum size, in bytes, of the full-text index.
//
// Returns:
// - error: If the full-text is already initialized.
func (c *Cache) FTInitWithJson(file string, maxSize int, maxBytes int, minWordLength int) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Verify that the ft cache is initialized
	if c.ft != nil {
		return errCacheAlreadyInitialized
	}

	// Initialize the FT
	return c.ftInitWithJson(file, maxSize, maxBytes, minWordLength)
}

// Initialize the full-text for the cache with a JSON file.
// This method is not thread-safe, and should only be called from an exported function.
//
// Parameters:
// - file: the path to the JSON file to initialize the full-text index with.
// - maxSize: the maximum number of words to store in the full-text index.
// - maxBytes: the maximum size, in bytes, of the full-text index.
//
// Returns:
// - error: Json file read error, or init with map error.
func (c *Cache) ftInitWithJson(file string, maxSize int, maxBytes int, minWordLength int) error {
	data, err := utils.ReadJson[map[string]map[string]any](file)
	if err != nil {
		return err
	}

	return c.ftInitWithMap(data, maxSize, maxBytes, minWordLength)
}

// insert is a method of the FullText struct that indexes all of the provided data.
// This function is not thread-safe and should only be called from an exported function.
//
// Parameters:
//   - data: A map of maps containing the data to be inserted. The entries are replaced by a copy where the
//     full-text fields are plain strings, because the originals could be in use somewhere else.
//
// Returns:
//   - An error if the full-text storage limit or byte-size limit is reached.
func (ft *FullText) insert(data map[string]map[string]any) error {
	// Create a new temp storage
	var ts *TempStorage = NewTempStorage(ft)

	// Loop through the data. The keys are sorted so that
	// searches return the results in the same order every time.
	for _, key := range slices.Sorted(maps.Keys(data)) {
		var value map[string]any = maps.Clone(data[key])
		if err := ft.insertFields(ts, key, value); err != nil {
			return err
		}

		data[key] = value
	}

	// Set the full-text cache to the temp map
	ts.updateFullText(ft)

	// Return nil for no errors
	return nil
}

// insertFields is a method of the FullText struct that indexes the full-text fields of a single cache entry.
// This function is not thread-safe and should only be called from an exported function.
//
// Parameters:
//   - ts: The temp storage to insert the words into.
//   - key: The key of the cache entry.
//   - value: The cache entry. The full-text fields are replaced by their plain string value.
//
// Returns:
//   - An error if the full-text storage limit or byte-size limit is reached.
func (ft *FullText) insertFields(ts *TempStorage, key string, value map[string]any) error {
	for _, field := range slices.Sorted(maps.Keys(value)) {
		ftv, ok := wftGetValue(value[field])
		if !ok {
			continue
		}

		value[field] = ftv
		ft.fields[key] = append(ft.fields[key], field)

		// Insert the value in the temp storage
		if err := ts.insert(ft, key, ftv); err != nil {
			return err
		}
	}

	return nil
}
