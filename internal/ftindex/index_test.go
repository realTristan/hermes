package ftindex

import (
	"fmt"
	"slices"
	"testing"
)

// containing returns a copy of the ids of the entries with a word that contains the query.
func containing(index *Index, query string, limit int) []uint32 {
	var result []uint32

	index.Containing(query, limit, func(ids []uint32) {
		result = slices.Clone(ids)
	})

	return result
}

func add(t *testing.T, index *Index, id uint32, text string) {
	t.Helper()

	if err := index.AddText(id, text); err != nil {
		t.Fatal(err)
	}
}

func words(index *Index) []string {
	var result []string
	for word := range index.All() {
		result = append(result, string(word))
	}

	return result
}

func TestIndex(t *testing.T) {
	index := New(0)
	add(t, index, 0, "one two two")
	add(t, index, 1, "two three")
	add(t, index, 70, "onetwo")

	if got := index.Exact("two"); !slices.Equal(got, []uint32{0, 1}) {
		t.Errorf("Exact() = %v", got)
	}

	if got := containing(index, "two", 10); !slices.Equal(got, []uint32{0, 1, 70}) {
		t.Errorf("Containing() = %v", got)
	}

	if got := containing(index, "two", 2); !slices.Equal(got, []uint32{0, 1}) {
		t.Errorf("Containing() = %v with a limit", got)
	}
}

// TestIndexReAdd checks that a word goes to the end if it was removed and added again.
func TestIndexReAdd(t *testing.T) {
	index := New(0)
	add(t, index, 0, "one")
	add(t, index, 1, "two")
	index.Remove(0)

	if index.Has("one") || index.Len() != 1 {
		t.Errorf("the word wasn't removed: %v", words(index))
	}

	add(t, index, 2, "one")

	if got := words(index); !slices.Equal(got, []string{"two", "one"}) || index.Len() != 2 {
		t.Errorf("words = %v", got)
	}
}

func TestCompact(t *testing.T) {
	index := New(0)
	add(t, index, 0, "one two")
	add(t, index, 1, "two three")
	add(t, index, 2, "two four")
	index.Remove(0)
	index.Compact([]uint32{0, 0, 1})

	if got := words(index); !slices.Equal(got, []string{"two", "three", "four"}) {
		t.Errorf("words = %v", got)
	}

	// Adding an id can't change the ids of the next word
	add(t, index, 2, "two")

	if two, three := index.Exact("two"), index.Exact("three"); !slices.Equal(two, []uint32{0, 1, 2}) || !slices.Equal(three, []uint32{0}) {
		t.Errorf("two = %v, three = %v", two, three)
	}
}

// TestRemoveCompacts checks that the removed words don't stay in the index forever.
func TestRemoveCompacts(t *testing.T) {
	index := New(0)

	for id := range uint32(1000) {
		add(t, index, id, fmt.Sprintf("word%d", id))
	}

	for id := range uint32(1000) {
		index.Remove(id)
	}

	if index.Len() != 0 || len(index.postings) > 2*minRemovedWords {
		t.Errorf("there are %d words, and %d of them weren't removed", len(index.postings), index.Len())
	}
}
