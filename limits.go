package hermes

import "fmt"

// limits is a struct that contains the maximum size of a full-text index.
type limits struct {
	// The maximum number of words. There is no limit if this is less than one.
	maxSize int

	// The maximum number of bytes. There is no limit if this is less than one.
	maxBytes int

	// The highest amount of bytes that the index could have right now. Measuring the exact
	// size is slow, so it's only done if this is higher than the limit.
	bytesEstimate int
}

const (
	// maxEmptySize is an upper bound for the size of an index without any words.
	maxEmptySize int = 32

	// maxWordOverhead is an upper bound for the number of bytes, excluding the word itself,
	// that inserting one word adds to the size of the index.
	maxWordOverhead int = 128
)

// newLimits creates the limits for an empty index.
func newLimits(maxSize int, maxBytes int) limits {
	return limits{
		maxSize:       maxSize,
		maxBytes:      maxBytes,
		bytesEstimate: maxEmptySize,
	}
}

// checkMaxSize is a method of the FullText struct that checks if there's room for a word.
// Parameters:
//   - word (string): The word that is going to be inserted.
//
// Returns:
//   - (error): An error if the maximum number of words has been reached, nil otherwise.
func (ft *FullText) checkMaxSize(word string) error {
	if ft.limits.maxSize < 1 || ft.words.Len() < ft.limits.maxSize || ft.words.Has(word) {
		return nil
	}

	return fmt.Errorf("full-text storage limit reached (%d/%d keys). load cancelled", ft.words.Len(), ft.limits.maxSize)
}

// checkMaxBytes is a method of the FullText struct that checks if the maximum number of bytes has been exceeded.
// Parameters:
//   - word (string): The word that was just inserted.
//
// Returns:
//   - (error): An error if the maximum number of bytes has been exceeded, nil otherwise.
func (ft *FullText) checkMaxBytes(word string) error {
	if ft.limits.maxBytes < 1 {
		return nil
	}

	ft.limits.bytesEstimate += len(word) + maxWordOverhead
	if ft.limits.bytesEstimate <= ft.limits.maxBytes {
		return nil
	}

	// There might not be enough room left, so measure how much there is
	var size int = ft.size()
	if size > ft.limits.maxBytes {
		return fmt.Errorf("full-text byte-size limit reached (%d/%d bytes). load cancelled", size, ft.limits.maxBytes)
	}

	ft.limits.bytesEstimate = size

	return nil
}
