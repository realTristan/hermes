// Package hermes is an in-memory cache with full-text search.
package hermes

import (
	"fmt"
	"maps"
	"slices"
	"sync"
)

// Maps never get smaller when their keys are deleted. The data is moved to a new map
// if less than one out of every shrinkRatio slots are used, unless it's small anyways.
const (
	minShrinkSize int = 1024
	shrinkRatio   int = 4
)

// Cache is a struct that represents an in-memory cache of key-value pairs.
// The cache can be used to store arbitrary data, and supports concurrent access through a mutex.
// Additionally, the cache can be configured to support full-text search using a FullText index.
// Fields:
//   - data (map[string]map[string]any): A map that stores the data in the cache. The keys of the map are strings that represent the cache keys, and the values are sub-maps that store the actual data under string keys. The sub-maps never change once they're in here.
//   - size (int): The highest number of keys that were in the data map.
//   - mutex (*sync.RWMutex): A RWMutex that guards access to the cache data.
//   - ft (*FullText): A FullText index that can be used for full-text search. If nil, full-text search is disabled.
type Cache struct {
	data  map[string]map[string]any
	size  int
	mutex *sync.RWMutex
	ft    *FullText
}

// InitCache is a function that initializes a new Cache struct and returns a pointer to it.
//
// Returns:
//   - A pointer to a new Cache struct.
func InitCache() *Cache {
	return &Cache{
		data:  make(map[string]map[string]any),
		mutex: &sync.RWMutex{},
	}
}

// Set is a method of the Cache struct that sets a value in the cache for the specified key.
// If the full-text index is initialized, the full-text fields are added to it as well.
// This function is thread-safe.
//
// Parameters:
//   - key: A string representing the key to set the value for.
//   - value: A map[string]any representing the value to set. This map doesn't change, and changing it later on doesn't affect the cache.
//
// Returns:
//   - An error if the key already exists, or if a full-text storage limit is reached. Otherwise, nil.
func (c *Cache) Set(key string, value map[string]any) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if _, ok := c.data[key]; ok {
		return fmt.Errorf("full-text cache key already exists (%s). delete it before setting it another value", key)
	}

	value = maps.Clone(value)

	if c.ft != nil {
		if err := c.ft.insert(key, value); err != nil {
			// Remove the words that were already inserted
			c.ft.delete(key)

			return err
		}
	}

	c.data[key] = value
	c.size = max(c.size, len(c.data))

	return nil
}

// Get is a method of the Cache struct that retrieves the value associated with the given key from the cache.
// This method is thread-safe.
//
// Parameters:
//   - key: A string representing the key to retrieve the value for.
//
// Returns:
//   - A map[string]any representing the value associated with the given key in the cache, or nil if the key doesn't exist.
//     This is the map stored in the cache. It must not be modified, use Delete and Set to change a value.
func (c *Cache) Get(key string) map[string]any {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return c.data[key]
}

// Exists is a method of the Cache struct that checks if a key exists in the cache.
// This method is thread-safe.
//
// Parameters:
//   - key: A string representing the key to check for existence in the cache.
//
// Returns:
//   - A boolean value indicating whether the key exists in the cache or not.
func (c *Cache) Exists(key string) bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	_, ok := c.data[key]

	return ok
}

// Delete is a method of the Cache struct that removes a key from the cache.
// If the full-text index is initialized, it is also removed from there.
// This method is thread-safe.
//
// Parameters:
//   - key: A string representing the key to remove from the cache.
//
// Returns:
//   - None
func (c *Cache) Delete(key string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.ft != nil {
		c.ft.delete(key)
	}

	delete(c.data, key)
	c.shrink()
}

// shrink is a method of the Cache struct that moves the data to a smaller map if most of it was deleted.
// This method is not thread-safe, and should only be called from an exported function.
func (c *Cache) shrink() {
	if c.size < minShrinkSize || len(c.data)*shrinkRatio > c.size {
		return
	}

	var data map[string]map[string]any = make(map[string]map[string]any, len(c.data))
	maps.Copy(data, c.data)

	c.data = data
	c.size = len(data)
}

// Clean is a method of the Cache struct that clears the cache contents.
// If the full-text index is initialized, it is also cleared.
// This method is thread-safe.
//
// Parameters:
//   - None
//
// Returns:
//   - None
func (c *Cache) Clean() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.ft != nil {
		c.ft.clean()
	}

	c.data = make(map[string]map[string]any)
	c.size = 0
}

// Keys is a method of the Cache struct that returns all the keys in the cache.
// This function is thread-safe.
//
// Returns:
//   - A slice of strings containing all the keys in the cache.
func (c *Cache) Keys() []string {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	var keys []string = make([]string, 0, len(c.data))

	return slices.AppendSeq(keys, maps.Keys(c.data))
}

// Values is a method of the Cache struct that gets all the values in the cache.
// This function is thread-safe.
//
// Returns:
//   - A slice of map[string]any representing all the values in the cache.
//     These are the maps stored in the cache. They must not be modified.
func (c *Cache) Values() []map[string]any {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	var values []map[string]any = make([]map[string]any, 0, len(c.data))

	return slices.AppendSeq(values, maps.Values(c.data))
}

// Entries is a method of the Cache struct that gets all the keys and values in the cache.
// This function is thread-safe.
//
// Returns:
//   - A new map with the keys and values. The values are the maps stored in the cache. They must not be modified.
func (c *Cache) Entries() map[string]map[string]any {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return maps.Clone(c.data)
}

// Length is a method of the Cache struct that returns the number of items stored in the cache.
// This function is thread-safe.
//
// Returns:
//   - An integer representing the number of items stored in the cache.
func (c *Cache) Length() int {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return len(c.data)
}
