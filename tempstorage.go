package hermes

import (
	"fmt"

	"github.com/realTristan/hermes/internal/ftindex"
	utils "github.com/realTristan/hermes/utils"
)

// TempStorage is a struct that holds the full-text data while values are being inserted.
// The maps are shared with the FullText object, so updateFullText must always be called
// once the inserts are done, even if one of them failed.
type TempStorage struct {
	data    map[string]any
	words   []string
	indices map[int]string
	keys    map[string]int
	index   int

	// The byte size of the data when it was last measured (sizeNotMeasured if it wasn't yet),
	// and the most that it could have grown by since then.
	size   int
	growth int
}

// maxWordOverhead is an upper bound for the number of bytes, excluding the word itself,
// that indexing one word adds to the encoded size of the storage.
const maxWordOverhead int = 128

// sizeNotMeasured is the size of a storage that hasn't been measured yet.
const sizeNotMeasured int = -1

// NewTempStorage is a function that creates a new TempStorage object for a given FullText object.
// Parameters:
//   - ft (*FullText): A pointer to the FullText object to create the TempStorage object for.
//
// Returns:
//   - (*TempStorage): A pointer to the newly created TempStorage object.
func NewTempStorage(ft *FullText) *TempStorage {
	return &TempStorage{
		data:    ft.storage,
		words:   ft.words,
		indices: ft.indices,
		keys:    ft.keys,
		index:   ft.index,
		size:    sizeNotMeasured,
	}
}

// updateFullText is a method of the TempStorage struct that updates the FullText object with the data in the TempStorage object.
// Parameters:
//   - ft (*FullText): A pointer to the FullText object to update.
//
// Returns:
//   - None.
func (ts *TempStorage) updateFullText(ft *FullText) {
	ft.storage = ts.data
	ft.words = ts.words
	ft.indices = ts.indices
	ft.keys = ts.keys
	ft.index = ts.index
}

// checkMaxBytes is a method of the TempStorage struct that checks if the storage byte-size limit has been exceeded.
// Measuring the size means encoding the whole storage, so it's only done when the limit could have been reached.
// Parameters:
//   - ft (*FullText): A pointer to the FullText object to check the storage limit against.
//   - word (string): The word that was just inserted.
//
// Returns:
//   - (error): An error if the storage limit has been exceeded, nil otherwise.
func (ts *TempStorage) checkMaxBytes(ft *FullText, word string) error {
	if ft.maxBytes <= 0 {
		return nil
	}

	// Skip measuring if there's enough room left
	ts.growth += len(word) + maxWordOverhead

	var (
		isMeasured bool = ts.size != sizeNotMeasured
		hasRoom    bool = ts.size+ts.growth <= ft.maxBytes
	)

	if isMeasured && hasRoom {
		return nil
	}

	// Measure the storage
	size, err := utils.Size(ts.data)
	if err != nil {
		return err
	}

	ts.size = size
	ts.growth = 0

	if size > ft.maxBytes {
		return fmt.Errorf("full-text byte-size limit reached (%d/%d bytes). load cancelled", size, ft.maxBytes)
	}

	return nil
}

// checkMaxSize is a method of the TempStorage struct that checks if there's room for another word.
// Parameters:
//   - ft (*FullText): A pointer to the FullText object to check the storage limit against.
//
// Returns:
//   - (error): An error if the storage limit has been reached, nil otherwise.
func (ts *TempStorage) checkMaxSize(ft *FullText) error {
	if ft.maxSize > 0 && len(ts.data) >= ft.maxSize {
		return fmt.Errorf("full-text storage limit reached (%d/%d keys). load cancelled", len(ts.data), ft.maxSize)
	}

	return nil
}

// update is a method of the TempStorage struct that adds a word of the provided cache key to the storage.
// Parameters:
//   - ft (*FullText): A pointer to the FullText object to check the storage limits against.
//   - word (string): The word to add.
//   - cacheKey (string): A string representing the cache key that the word belongs to.
//
// Returns:
//   - (error): An error if a storage limit has been reached, nil otherwise.
func (ts *TempStorage) update(ft *FullText, word string, cacheKey string) error {
	current, exists := ts.data[word]
	if !exists {
		if err := ts.checkMaxSize(ft); err != nil {
			return err
		}

		ts.words = append(ts.words, word)
	}

	// The key being inserted always has the highest index
	updated, changed := ftindex.AddIndex(current, ts.keys[cacheKey])
	if !changed {
		return nil
	}

	ts.data[word] = updated

	return ts.checkMaxBytes(ft, word)
}

// updateKeys is a method of the TempStorage struct that assigns the next index to a cache key, if it doesn't have one yet.
// Parameters:
//   - cacheKey (string): A string representing the cache key.
//
// Returns:
//   - None.
func (ts *TempStorage) updateKeys(cacheKey string) {
	if _, ok := ts.keys[cacheKey]; ok {
		return
	}

	ts.index++
	ts.indices[ts.index] = cacheKey
	ts.keys[cacheKey] = ts.index
}

// insert is a method of the TempStorage struct that inserts the words of a value into the temp storage.
// Parameters:
//   - ft (*FullText): A pointer to the FullText object to check the storage limit against.
//   - cacheKey (string): A string representing the cache key to insert.
//   - ftv (string): A string representing the value to insert.
//
// Returns:
//   - (error): An error if the storage limit has been reached, nil otherwise.
func (ts *TempStorage) insert(ft *FullText, cacheKey string, ftv string) error {
	// Set the cache key in the temp storage keys
	ts.updateKeys(cacheKey)

	// Loop through the words
	for _, word := range utils.Words(ftv, ft.minWordLength) {
		if err := ts.update(ft, word, cacheKey); err != nil {
			return err
		}
	}

	// Return no error
	return nil
}
