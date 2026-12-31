package ftindex

import (
	"sync"

	utils "github.com/realTristan/hermes/utils"
)

// Exact is a method of the Index struct that finds the entries with a word that is the same as the query.
// Parameters:
//   - word (string): The normalized query.
//
// Returns:
//   - []uint32: The ids of the entries, in ascending order. This slice must not be modified.
func (x *Index) Exact(word string) []uint32 {
	position, ok := x.findWord(word)
	if !ok {
		return nil
	}

	return x.postings[position]
}

// Containing is a method of the Index struct that finds the entries with a word that contains the query.
// Parameters:
//   - query (string): The normalized query.
//   - limit (int): The maximum number of entries to find.
//   - use (func(ids []uint32)): Gets called with the ids of the entries, without duplicates. The
//     slice can't be used after the function returns, because it's used again for other searches.
//
// Returns:
//   - None
func (x *Index) Containing(query string, limit int, use func(ids []uint32)) {
	var found *idSet = idSets.Get().(*idSet)

	x.words.findContaining(query, func(position uint32) bool {
		return found.addAll(x.postings[position], limit)
	})

	use(found.ids)
	found.clear()
	idSets.Put(found)
}

// Candidates is a method of the Index struct that finds the entries that could contain a query. It uses
// the query word with the least amount of entries.
// Parameters:
//   - queryWords ([]string): The query, split into at least two words.
//
// Returns:
//   - []uint32: The ids of the entries, in ascending order. This slice must not be modified.
//   - bool: false if none of the words are in the index, for example because they're shorter
//     than the min word length. Every entry has to be checked if that's the case.
func (x *Index) Candidates(queryWords []string) ([]uint32, bool) {
	// Don't include the last word from the query, because it might not be a full word
	var (
		fullWords []string = queryWords[:len(queryWords)-1]
		smallest  []uint32
	)

	for i, queryWord := range fullWords {
		for _, word := range utils.Words(queryWord, x.minWordLength) {
			var ids []uint32 = x.Exact(word)

			// The first word has to be in the index
			if len(ids) == 0 && i == 0 {
				return nil, true
			}

			if isSmaller(ids, smallest) {
				smallest = ids
			}
		}
	}

	return smallest, len(smallest) > 0
}

// isSmaller checks if there are fewer ids than the smallest slice so far. Empty slices don't count.
func isSmaller(ids []uint32, smallest []uint32) bool {
	if len(ids) == 0 {
		return false
	}

	return len(smallest) == 0 || len(ids) < len(smallest)
}

// bitsPerWord is the number of ids that fit in an uint64.
const bitsPerWord uint32 = 64

// idSets contains the sets that aren't being used, so that a search doesn't have to create a new one.
var idSets sync.Pool = sync.Pool{
	New: func() any {
		return &idSet{}
	},
}

// idSet is an ordered set of ids. It uses one bit for every id to check if it was already added.
type idSet struct {
	ids  []uint32
	seen []uint64
}

// addAll adds ids to the set until it reaches the limit. It returns false if the limit was reached.
func (s *idSet) addAll(ids []uint32, limit int) bool {
	for _, id := range ids {
		if len(s.ids) >= limit {
			return false
		}

		s.add(id)
	}

	return len(s.ids) < limit
}

// add adds an id to the set, unless it was already added.
func (s *idSet) add(id uint32) {
	var (
		word int    = int(id / bitsPerWord)
		bit  uint64 = 1 << (id % bitsPerWord)
	)

	if word >= len(s.seen) {
		s.seen = append(s.seen, make([]uint64, word+1-len(s.seen))...)
	}

	if s.seen[word]&bit != 0 {
		return
	}

	s.seen[word] |= bit
	s.ids = append(s.ids, id)
}

// clear removes all of the ids. Only the bits that were used are cleared, because
// there could be a lot more of them.
func (s *idSet) clear() {
	for _, id := range s.ids {
		s.seen[id/bitsPerWord] = 0
	}

	s.ids = s.ids[:0]
}
