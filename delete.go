package hermes

import "slices"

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
	c.delete(key)
}

// delete is a method of the Cache struct that removes a key from the cache.
// If the full-text index is initialized, it is also removed from there.
// This method is not thread-safe and should only be called from an exported function.
//
// Parameters:
//   - key: A string representing the key to remove from the cache.
//
// Returns:
//   - None
func (c *Cache) delete(key string) {
	// Delete the key from the FT cache
	if c.ft != nil {
		c.ft.delete(key)
	}

	// Delete the key from the cache
	delete(c.data, key)
}

// delete is a method of the FullText struct that removes a key from the full-text storage.
// This function is not thread-safe and should only be called from an exported function.
//
// Parameters:
//   - key: A string representing the key to remove from the full-text storage.
//
// Returns:
//   - None
func (ft *FullText) delete(key string) {
	// Get the index of the key
	index, ok := ft.keys[key]
	if !ok {
		return
	}

	// Remove the index from every word, and only keep the words that are still in use
	var words []string = ft.words[:0]
	for _, word := range ft.words {
		switch v := ft.storage[word].(type) {
		case int:
			if v == index {
				delete(ft.storage, word)
				continue
			}
		case []int:
			if i, found := slices.BinarySearch(v, index); !found {
				break
			} else if v = slices.Delete(v, i, i+1); len(v) == 1 {
				ft.storage[word] = v[0]
			} else {
				ft.storage[word] = v
			}
		}
		words = append(words, word)
	}
	clear(ft.words[len(words):])
	ft.words = words

	// Remove the key
	delete(ft.keys, key)
	delete(ft.indices, index)
	delete(ft.fields, key)
}
