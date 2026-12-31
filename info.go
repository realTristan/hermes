package hermes

import (
	"maps"

	utils "github.com/realTristan/hermes/utils"
)

// The keys that are in more than one of the info maps.
const (
	infoKeys     string = "keys"
	infoFullText string = "full-text"
)

// Info is a method of the Cache struct that returns a map with the cache and full-text info.
// This method is thread-safe.
// An error is returned if the full-text index is not initialized.
//
// Returns:
//   - A map[string]any representing the cache and full-text info.
//   - An error if the full-text index is not initialized.
func (c *Cache) Info() (map[string]any, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return c.info()
}

// info is a method of the Cache struct that returns a map with the cache and full-text info.
// This method is not thread-safe, and should only be called from an exported function.
// An error is returned if the full-text index is not initialized.
//
// Returns:
//   - A map[string]any representing the cache and full-text info.
//   - An error if the full-text index is not initialized.
func (c *Cache) info() (map[string]any, error) {
	var info map[string]any = map[string]any{
		infoKeys: len(c.data),
	}

	ftInfo, err := c.fullTextInfo()
	if err != nil {
		return info, err
	}

	info[infoFullText] = ftInfo

	return info, nil
}

// InfoForTesting is a method of the Cache struct that returns a map with the cache and full-text info for testing purposes.
// This method is thread-safe.
// An error is returned if the full-text index is not initialized.
//
// Returns:
//   - A map[string]any representing the cache and full-text info for testing purposes.
//   - An error if the full-text index is not initialized.
func (c *Cache) InfoForTesting() (map[string]any, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return c.infoForTesting()
}

// infoForTesting is a method of the Cache struct that returns a map with the cache and full-text info for testing purposes.
// This method is not thread-safe, and should only be called from an exported function.
// An error is returned if the full-text index is not initialized.
//
// Returns:
//   - A map[string]any representing the cache and full-text info for testing purposes.
//   - An error if the full-text index is not initialized.
func (c *Cache) infoForTesting() (map[string]any, error) {
	var info map[string]any = map[string]any{
		infoKeys: len(c.data),
		"data":   maps.Clone(c.data),
	}

	ftInfo, err := c.fullTextInfo()
	if err != nil {
		return info, err
	}

	// Add everything that's in the full-text index as well
	ftInfo["storage"] = c.ft.copyStorage()
	ftInfo["indices"] = maps.Clone(c.ft.indices)
	info[infoFullText] = ftInfo

	return info, nil
}

// fullTextInfo is a method of the Cache struct that returns a map with the full-text info.
// This method is not thread-safe, and should only be called from an exported function.
//
// Returns:
//   - A map[string]any representing the full-text info.
//   - An error if the full-text index is not initialized.
func (c *Cache) fullTextInfo() (map[string]any, error) {
	if c.ft == nil {
		return nil, errInfoNotInitialized
	}

	size, err := utils.Size(c.ft.storage)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		infoKeys: len(c.ft.storage),
		"index":  c.ft.index,
		"size":   size,
	}, nil
}
