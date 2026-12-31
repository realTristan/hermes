// Package ftindex contains the full-text index that is used with and without a cache.
//
// An index maps each word to the ids of the entries that contain it. The package that
// is using the index chooses the ids, and stores the entries.
package ftindex

import (
	"iter"
	"slices"

	utils "github.com/realTristan/hermes/utils"
)

const (
	// Removed words stay in the word list until there are more than this many of them, and
	// they're also more than one out of every maxRemovedRatio words.
	minRemovedWords int = 64
	maxRemovedRatio int = 4
)

// Index is a struct that maps words to the ids of the entries that contain them.
// It is not thread-safe.
type Index struct {
	words wordList

	// The ids for each word, in ascending order. There are none if the word was removed.
	postings [][]uint32

	// The number of words that weren't removed
	length int

	// The minimum length, in bytes, of the words in the index
	minWordLength int
}

// New is a function that creates an empty index.
// Parameters:
//   - minWordLength (int): The minimum length, in bytes, of the words in the index.
//
// Returns:
//   - *Index: The index.
func New(minWordLength int) *Index {
	return &Index{
		words:         newWordList(0, 0),
		minWordLength: minWordLength,
	}
}

// Len is a method of the Index struct that returns the number of words in the index.
//
// Returns:
//   - int: The number of words.
func (x *Index) Len() int {
	return x.length
}

// MinWordLength is a method of the Index struct that returns the minimum length of the words in the index.
//
// Returns:
//   - int: The minimum length, in bytes.
func (x *Index) MinWordLength() int {
	return x.minWordLength
}

// All is a method of the Index struct that iterates over the words and their ids, in the order that the words were added.
//
// Returns:
//   - iter.Seq2[[]byte, []uint32]: The words and their ids. These must not be modified.
func (x *Index) All() iter.Seq2[[]byte, []uint32] {
	return func(yield func([]byte, []uint32) bool) {
		for i, ids := range x.postings {
			if len(ids) == 0 {
				continue
			}

			if !yield(x.words.at(uint32(i)), ids) {
				return
			}
		}
	}
}

// Has is a method of the Index struct that checks if a word is in the index.
// Parameters:
//   - word (string): The word.
//
// Returns:
//   - bool: true if the word is in the index, false otherwise.
func (x *Index) Has(word string) bool {
	return len(x.Exact(word)) > 0
}

// Add is a method of the Index struct that adds an id to a word.
// Parameters:
//   - id (uint32): The id to add. It can't be lower than the ids that were added before.
//   - word (string): The word to add it to.
//
// Returns:
//   - error: An error if the index is full.
func (x *Index) Add(id uint32, word string) error {
	position, err := x.findOrAddWord(word)
	if err != nil {
		return err
	}

	// The ids are ascending, so if it was already added then it's the last one
	var ids []uint32 = x.postings[position]
	if len(ids) > 0 && ids[len(ids)-1] == id {
		return nil
	}

	if len(ids) == 0 {
		x.length++
	}

	x.postings[position] = append(ids, id)

	return nil
}

// AddText is a method of the Index struct that adds an id to every word in a text.
// Parameters:
//   - id (uint32): The id to add. It can't be lower than the ids that were added before.
//   - text (string): The text.
//
// Returns:
//   - error: An error if the index is full.
func (x *Index) AddText(id uint32, text string) error {
	for _, word := range utils.Words(text, x.minWordLength) {
		if err := x.Add(id, word); err != nil {
			return err
		}
	}

	return nil
}

// findOrAddWord returns the position of a word. New words are always added at the end, even if they
// were in the index before, so that the order only depends on when a word was last added.
func (x *Index) findOrAddWord(word string) (uint32, error) {
	position, ok := x.findWord(word)
	if ok {
		return position, nil
	}

	position, err := x.words.add(word)
	if err != nil {
		return 0, err
	}

	x.postings = append(x.postings, nil)

	return position, nil
}

// findWord returns the position of a word that wasn't removed.
func (x *Index) findWord(word string) (uint32, bool) {
	return x.words.find(word, func(position uint32) bool {
		return len(x.postings[position]) > 0
	})
}

// Remove is a method of the Index struct that removes an id from every word. Words without any ids are removed as well.
// Parameters:
//   - id (uint32): The id to remove.
//
// Returns:
//   - None
func (x *Index) Remove(id uint32) {
	for i, ids := range x.postings {
		if len(ids) == 0 || id < ids[0] || id > ids[len(ids)-1] {
			continue
		}

		position, found := slices.BinarySearch(ids, id)
		if !found {
			continue
		}

		x.postings[i] = slices.Delete(ids, position, position+1)
		if len(x.postings[i]) == 0 {
			x.postings[i] = nil
			x.length--
		}
	}

	if x.hasTooManyRemovedWords() {
		x.Compact(nil)
	}
}

// hasTooManyRemovedWords checks if the removed words are taking up too much memory.
func (x *Index) hasTooManyRemovedWords() bool {
	var removed int = len(x.postings) - x.length

	return removed > minRemovedWords && removed*maxRemovedRatio > len(x.postings)
}

// Compact is a method of the Index struct that moves the index to new slices that are exactly as big as they need to be.
// Parameters:
//   - newIDs ([]uint32): The new id for each of the current ones, which has to keep them in the same order. The ids don't change if this is nil.
//
// Returns:
//   - None
func (x *Index) Compact(newIDs []uint32) {
	var (
		compacted *Index   = x.newCompacted()
		allIDs    []uint32 = make([]uint32, 0, x.countIDs())
	)

	for word, ids := range x.All() {
		var start int = len(allIDs)

		allIDs = appendIDs(allIDs, ids, newIDs)

		// Limit the capacity, so that adding an id to this word doesn't overwrite the next one
		compacted.postings = append(compacted.postings, slices.Clip(allIDs[start:]))
		compacted.words.copyWord(word)
	}

	*x = *compacted
}

// newCompacted returns an empty index with exactly enough room for the words in this one.
func (x *Index) newCompacted() *Index {
	var textLength int = 0

	for word := range x.All() {
		textLength += len(word) + separatorLength
	}

	return &Index{
		words:         newWordList(x.length, textLength),
		postings:      make([][]uint32, 0, x.length),
		length:        x.length,
		minWordLength: x.minWordLength,
	}
}

// countIDs returns the total number of ids for all of the words.
func (x *Index) countIDs() int {
	var count int = 0

	for _, ids := range x.postings {
		count += len(ids)
	}

	return count
}

// appendIDs appends ids to a slice, and replaces them with the new ones if there are any.
func appendIDs(result []uint32, ids []uint32, newIDs []uint32) []uint32 {
	if newIDs == nil {
		return append(result, ids...)
	}

	for _, id := range ids {
		result = append(result, newIDs[id])
	}

	return result
}
