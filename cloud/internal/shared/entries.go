package shared

import (
	hermes "github.com/realTristan/hermes"
)

// Entries is a function that returns all of the entries in the cache.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - map[string]map[string]any: The keys and values of the entries.
func Entries(c *hermes.Cache) map[string]map[string]any {
	var entries map[string]map[string]any = map[string]map[string]any{}

	for _, key := range c.Keys() {
		// The key could have been deleted since getting the keys
		if value := c.Get(key); value != nil {
			entries[key] = value
		}
	}

	return entries
}
