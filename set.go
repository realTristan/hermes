package hermes

import (
	"fmt"
	"maps"
)

// Set is a method of the Cache struct that sets a value in the cache for the specified key.
// This function is thread-safe.
//
// Parameters:
//   - key: A string representing the key to set the value for.
//   - value: A map[string]any representing the value to set.
//
// Returns:
//   - Error
func (c *Cache) Set(key string, value map[string]any) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return c.set(key, value)
}

// set is a method of the Cache struct that sets a value in the cache for the specified key.
// This function is not thread-safe, and should only be called from an exported function.
// If the full-text index is initialized, the full-text fields are added to it as well.
//
// Parameters:
//   - key: A string representing the key to set the value for.
//   - value: A map[string]any representing the value to set.
//
// Returns:
//   - An error if the key already exists, or if a full-text storage limit is reached. Otherwise, nil.
func (c *Cache) set(key string, value map[string]any) error {
	if _, ok := c.data[key]; ok {
		return fmt.Errorf("full-text cache key already exists (%s). delete it before setting it another value", key)
	}

	// Copy the value, so that the map that was passed in doesn't change, and
	// so that changing it later on doesn't affect the cache
	value = maps.Clone(value)

	// Update the value in the FT cache
	if c.ft != nil {
		if err := c.ftSet(key, value); err != nil {
			return err
		}
	}

	// Update the value in the cache
	c.data[key] = value

	// Return nil for no error
	return nil
}

// ftSet is a method of the Cache struct that sets a value in the full-text cache for the specified key.
// This function is not thread-safe, and should only be called from an exported function.
//
// Parameters:
//   - key: A string representing the key to set the value for.
//   - value: A map[string]any representing the value to set. The full-text fields are replaced by their plain string value.
//
// Returns:
//   - An error if the full-text storage limit or byte-size limit is reached. Otherwise, nil.
func (c *Cache) ftSet(key string, value map[string]any) error {
	var (
		ts  *TempStorage = NewTempStorage(c.ft)
		err error        = c.ft.insertFields(ts, key, value)
	)
	ts.updateFullText(c.ft)

	// If there was an error, remove the words that were already inserted
	if err != nil {
		c.ft.delete(key)
	}

	return err
}
