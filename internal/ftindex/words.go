package ftindex

import (
	"bytes"
	"errors"
	"hash/maphash"
	"math"
	"sort"
)

// separator is stored after each word. Words and normalized queries never contain it, because they
// don't have any whitespace other than a space.
const (
	separator       byte = '\n'
	separatorLength int  = 1
)

// maxTextLength is the most text that a word list can have, because the offsets are stored as an uint32.
const maxTextLength int = math.MaxUint32

// ErrFull is returned if a word can't be added because there is too much text.
var ErrFull error = errors.New("full-text index is full")

// wordList is an ordered list of unique words. All of them are stored in a single slice, so
// that there are no pointers or headers for each word, and so that they can be searched at once.
type wordList struct {
	text  []byte
	ends  []uint32
	table Table
	seed  maphash.Seed
}

// newWordList creates an empty word list with enough room for a number of words and bytes.
func newWordList(words int, textLength int) wordList {
	return wordList{
		text:  make([]byte, 0, textLength),
		ends:  make([]uint32, 0, words),
		table: NewTable(words),
		seed:  maphash.MakeSeed(),
	}
}

// at returns the word at a position. The slice must not be modified.
func (w *wordList) at(position uint32) []byte {
	var (
		start uint32 = w.start(position)
		end   uint32 = w.ends[position]
	)

	return w.text[start:end]
}

// start returns the offset of the first byte of a word.
func (w *wordList) start(position uint32) uint32 {
	if position == 0 {
		return 0
	}

	// Skip the separator of the word before this one
	return w.ends[position-1] + uint32(separatorLength)
}

// find returns the position of a word, or false if it isn't in the list. A word can be in
// the list more than once if it was removed and added again, so isUsed is called to
// skip the ones that were removed.
func (w *wordList) find(word string, isUsed func(position uint32) bool) (uint32, bool) {
	return w.table.Find(maphash.String(w.seed, word), func(position uint32) bool {
		return string(w.at(position)) == word && isUsed(position)
	})
}

// add adds a word to the end of the list, and returns its position.
func (w *wordList) add(word string) (uint32, error) {
	if len(w.text)+len(word) >= maxTextLength {
		return 0, ErrFull
	}

	w.text = append(w.text, word...)

	return w.finishWord(), nil
}

// copyWord adds a word from another list that has at most as much text as this one can store.
func (w *wordList) copyWord(word []byte) {
	w.text = append(w.text, word...)
	w.finishWord()
}

// finishWord adds the text after the last separator as a word, and returns its position.
func (w *wordList) finishWord() uint32 {
	var position uint32 = uint32(len(w.ends)) //nolint:gosec // there are fewer words than bytes

	w.ends = append(w.ends, uint32(len(w.text))) //nolint:gosec // see maxTextLength
	w.text = append(w.text, separator)
	w.table.Insert(w.hashAt(position), position, w.hashAt)

	return position
}

// hashAt returns the hash of the word at a position.
func (w *wordList) hashAt(position uint32) uint64 {
	return maphash.Bytes(w.seed, w.at(position))
}

// findContaining calls a function with the position of every word that contains the
// query, in the order that they were added, until the function returns false.
func (w *wordList) findContaining(query string, yield func(position uint32) bool) {
	var (
		pattern []byte = []byte(query)
		offset  int    = 0
	)

	for offset < len(w.text) {
		var i int = bytes.Index(w.text[offset:], pattern)
		if i < 0 {
			return
		}

		var position uint32 = w.positionOf(offset + i)
		if !yield(position) {
			return
		}

		// Continue at the next word, so that every word is only found once
		offset = int(w.ends[position]) + separatorLength
	}
}

// positionOf returns the position of the word that has the byte at an offset.
func (w *wordList) positionOf(offset int) uint32 {
	var position int = sort.Search(len(w.ends), func(i int) bool {
		return int(w.ends[i]) >= offset
	})

	return uint32(position) //nolint:gosec // there are fewer words than bytes
}
