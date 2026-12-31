package ftindex

import (
	"iter"
	"slices"
	"strings"

	utils "github.com/realTristan/hermes/utils"
)

// Store is where the entries that belong to the ids of an index are stored.
type Store interface {
	// Entry returns the entry that belongs to an id.
	Entry(id uint32) map[string]any

	// Entries returns the entries that belong to a slice of ids, in the same order. It
	// never returns nil.
	Entries(ids []uint32) []map[string]any

	// IDs returns the ids of all the entries, in ascending order.
	IDs() []uint32
}

// Search is a method of the Index struct that finds the entries that contain a query.
// Parameters:
//   - store (Store): The store with the entries.
//   - sp (SearchParams): The parameters, after calling NormalizeWords.
//
// Returns:
//   - []map[string]any: The entries.
func (x *Index) Search(store Store, sp SearchParams) []map[string]any {
	// If there's only one word, search for the words containing it
	var words []string = strings.Split(sp.Query, " ")
	if len(words) == 1 && slices.Equal(utils.Words(sp.Query, 0), words) {
		return x.SearchOneWord(store, sp)
	}

	// The words in the index don't have any punctuation around them, so a word
	// like "guide," can only be found in the values
	if len(words) == 1 {
		return searchPhrase(store, store.IDs(), nil, sp)
	}

	ids, found := x.Candidates(words)
	if !found {
		ids = store.IDs()
	}

	return searchPhrase(store, ids, x.firstWordIDs(sp.Query), sp)
}

// SearchOneWord is a method of the Index struct that finds the entries with a word that contains
// the query, or that is the same as the query if the search is strict.
// Parameters:
//   - store (Store): The store with the entries.
//   - sp (SearchParams): The parameters, after calling NormalizeWords.
//
// Returns:
//   - []map[string]any: The entries.
func (x *Index) SearchOneWord(store Store, sp SearchParams) []map[string]any {
	if sp.Strict {
		var ids []uint32 = x.Exact(sp.Query)

		return store.Entries(ids[:min(len(ids), sp.Limit)])
	}

	var result []map[string]any

	x.Containing(sp.Query, sp.Limit, func(ids []uint32) {
		result = store.Entries(ids)
	})

	return result
}

// SearchValues is a function that finds the entries with a value that contains the query.
// Parameters:
//   - entries (iter.Seq[map[string]any]): The entries to search in.
//   - sp (SearchParams): The parameters, after calling NormalizeValue.
//
// Returns:
//   - []map[string]any: The entries.
func SearchValues(entries iter.Seq[map[string]any], sp SearchParams) []map[string]any {
	return filter(entries, sp.Limit, func(entry map[string]any) bool {
		return hasValue(entry, sp.Query, sp.Schema)
	})
}

// SearchWithKey is a function that finds the entries where the value of a key contains the query.
// Parameters:
//   - entries (iter.Seq[map[string]any]): The entries to search in.
//   - sp (SearchParams): The parameters, after calling NormalizeKey.
//
// Returns:
//   - []map[string]any: The entries.
func SearchWithKey(entries iter.Seq[map[string]any], sp SearchParams) []map[string]any {
	return filter(entries, sp.Limit, func(entry map[string]any) bool {
		return valueContains(entry[sp.Key], sp.Query)
	})
}

// searchPhrase returns the entries with a value that contains the entire query. They also have
// to be in firstIDs, unless it's empty.
func searchPhrase(store Store, ids []uint32, firstIDs []uint32, sp SearchParams) []map[string]any {
	var result []map[string]any = []map[string]any{}

	for _, id := range ids {
		if len(result) >= sp.Limit {
			break
		}

		var entry map[string]any = store.Entry(id)
		if hasPhrase(entry, sp.Query) && isAllowed(firstIDs, id) {
			result = append(result, entry)
		}
	}

	return result
}

// firstWordIDs returns the ids of the entries that contain the first word of a query. The other
// words don't have to be checked, because in a phrase they always start and end at a full word. There
// are no ids if the query starts with something that isn't a word, like a dash.
func (x *Index) firstWordIDs(query string) []uint32 {
	first, _, _ := strings.Cut(query, " ")

	var words []string = utils.Words(first, 0)
	if len(words) == 0 {
		return nil
	}

	return x.Exact(words[0])
}

// isAllowed checks if an id is in a sorted slice. Every id is allowed if the slice is empty.
func isAllowed(ids []uint32, id uint32) bool {
	if len(ids) == 0 {
		return true
	}

	_, found := slices.BinarySearch(ids, id)

	return found
}

// filter returns the entries that match, until the limit is reached.
func filter(entries iter.Seq[map[string]any], limit int, matches func(entry map[string]any) bool) []map[string]any {
	var result []map[string]any = []map[string]any{}

	for entry := range entries {
		if len(result) >= limit {
			break
		}

		if matches(entry) {
			result = append(result, entry)
		}
	}

	return result
}

// hasPhrase checks if any of the values in an entry contain a normalized query.
func hasPhrase(entry map[string]any, query string) bool {
	for _, value := range entry {
		if text, ok := value.(string); ok && utils.ContainsPhrase(text, query) {
			return true
		}
	}

	return false
}

// hasValue checks if any of the fields in a schema contain a lowercase query. If
// the schema is empty, then all of the fields are checked.
func hasValue(entry map[string]any, query string, schema map[string]bool) bool {
	var checkAll bool = len(schema) == 0

	for field, value := range entry {
		if !checkAll && !schema[field] {
			continue
		}

		if valueContains(value, query) {
			return true
		}
	}

	return false
}

// valueContains checks if a value is a string that contains a lowercase query.
func valueContains(value any, query string) bool {
	text, ok := value.(string)

	return ok && strings.Contains(strings.ToLower(text), query)
}
