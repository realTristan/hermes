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

	// Remove the entry
	ft.removeIndex(index)
	delete(ft.keys, key)
	delete(ft.indices, index)
	delete(ft.fields, key)
}

// removeIndex is a method of the FullText struct that removes an index from every word. Words that aren't in use anymore are deleted.
// This function is not thread-safe and should only be called from an exported function.
//
// Parameters:
//   - index: The index to remove.
//
// Returns:
//   - None
func (ft *FullText) removeIndex(index int) {
	var words []string = ft.words[:0]

	for _, word := range ft.words {
		if ft.removeWordIndex(word, index) {
			words = append(words, word)
		}
	}

	// Let go of the strings that are left over at the end
	clear(ft.words[len(words):])
	ft.words = words
}

// removeWordIndex is a method of the FullText struct that removes an index from a single word in the storage.
// This function is not thread-safe and should only be called from an exported function.
//
// Parameters:
//   - word: The word to remove the index from.
//   - index: The index to remove.
//
// Returns:
//   - A boolean value indicating whether the word is still in use.
func (ft *FullText) removeWordIndex(word string, index int) bool {
	switch v := ft.storage[word].(type) {
	case int:
		if v == index {
			delete(ft.storage, word)

			return false
		}

	case []int:
		i, found := slices.BinarySearch(v, index)
		if !found {
			return true
		}

		ft.storage[word] = shrinkIndices(slices.Delete(v, i, i+1))
	}

	return true
}

// shrinkIndices returns the storage value for a slice of indices, which is an int if there's only one.
func shrinkIndices(indices []int) any {
	if len(indices) == 1 {
		return indices[0]
	}

	return indices
}
