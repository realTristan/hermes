package hermes

// When you delete a number of keys from the cache, the index remains
// the same. Over time, this number will grow to be very large, and will
// cause the cache to use a lot of memory. This function resets the indices
// to be sequential, starting from 0.
// This function is thread-safe.
func (c *Cache) FTSequenceIndices() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.ft != nil {
		c.ft.sequenceIndices()
	}
}

// When you delete a number of keys from the cache, the index remains
// the same. Over time, this number will grow to be very large, and will
// cause the cache to use a lot of memory. This function resets the indices
// to be sequential, starting from 0.
// This function is not thread-safe, and should only be called from
// an exported function.
func (ft *FullText) sequenceIndices() {
	var (
		newIndices map[int]int    = make(map[int]int, len(ft.indices))
		indices    map[int]string = make(map[int]string, len(ft.indices))
	)

	// Assign the new indices. Going through them in ascending
	// order keeps the slices in the storage sorted.
	for i, index := range ft.sortedIndices() {
		var key string = ft.indices[index]

		newIndices[index] = i
		indices[i] = key
		ft.keys[key] = i
	}

	// Update the ft storage, indices, and index
	ft.replaceIndices(newIndices)
	ft.indices = indices
	ft.index = len(indices)
}

// replaceIndices is a method of the FullText struct that replaces every index in the storage.
// This function is not thread-safe, and should only be called from an exported function.
//
// Parameters:
//   - newIndices: A map of the current indices to the new ones.
//
// Returns:
//   - None
func (ft *FullText) replaceIndices(newIndices map[int]int) {
	for word, data := range ft.storage {
		switch v := data.(type) {
		case int:
			ft.storage[word] = newIndices[v]

		case []int:
			for i, index := range v {
				v[i] = newIndices[index]
			}
		}
	}
}
