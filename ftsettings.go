package hermes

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

	if c.ft == nil {
		return errLimitsNotInitialized
	}

	if c.ft.limits.maxBytes == maxBytes {
		return nil
	}

	var size int = c.ft.size()
	if maxBytes > 0 && size > maxBytes {
		return errStorageTooBig
	}

	c.ft.limits.maxBytes = maxBytes
	c.ft.limits.bytesEstimate = size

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

	if c.ft == nil {
		return errLimitsNotInitialized
	}

	if maxSize > 0 && c.ft.words.Len() > maxSize && maxSize != c.ft.limits.maxSize {
		return errStorageTooBig
	}

	c.ft.limits.maxSize = maxSize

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

	if c.ft == nil {
		return errLimitsNotInitialized
	}

	if minWordLength == c.ft.words.MinWordLength() {
		return nil
	}

	rebuilt, err := c.ft.rebuild(minWordLength)
	if err != nil {
		return err
	}

	c.ft = rebuilt

	return nil
}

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

// FTClean is a method of the Cache struct that clears the full-text cache contents.
// If the full-text index is not initialized, this method returns an error.
// Otherwise, the full-text index storage and indices are cleared, and this method returns nil.
// This method is thread-safe.
//
// Returns:
//   - error: An error object. If no error occurs, this will be nil.
func (c *Cache) FTClean() error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.ft == nil {
		return errStorageNotInitialized
	}

	c.ft.clean()

	return nil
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

	if c.ft == nil {
		return nil, errStorageNotInitialized
	}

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

	if c.ft == nil {
		return -1, errLimitsNotInitialized
	}

	return c.ft.size(), nil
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

	if c.ft == nil {
		return -1, errLimitsNotInitialized
	}

	return c.ft.words.Len(), nil
}
