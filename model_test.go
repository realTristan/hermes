package hermes_test

import (
	"fmt"
	"maps"
	"math/rand"
	"runtime"
	"slices"
	"strings"
	"testing"

	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/internal/bench"
	utils "github.com/realTristan/hermes/utils"
)

const (
	modelMinWordLength = 3
	modelNoLimit       = 1 << 20
)

// modelWords are the words that the random texts are made of. Some of them contain each other,
// and some of them are too short to be in the index.
var modelWords = []string{"computer", "microcomputer", "Computer", "science", "sci", "to", "of", "CS-135", "caf\u00e9", "\u0130stanbul", "a\u00a0b", "art,design", "x"}

// model is a slow implementation of the cache that is only used to check the results. It
// searches by going through every text.
type model map[string]string

// search returns the sorted keys of the texts that match.
func (m model) search(query string, strict bool) []string {
	query = utils.NormalizeQuery(query)

	return slices.Sorted(func(yield func(string) bool) {
		for key, text := range m {
			if modelMatches(text, query, strict) && !yield(key) {
				return
			}
		}
	})
}

// modelMatches checks if a text matches a normalized query.
func modelMatches(text string, query string, strict bool) bool {
	words := utils.Words(text, modelMinWordLength)

	first, _, isPhrase := strings.Cut(query, " ")
	if isPhrase {
		return hasFullWords(words, first) && strings.Contains(utils.NormalizeQuery(text), query)
	}

	// The words in the index don't have any punctuation around them
	if !slices.Equal(utils.Words(query, 0), []string{query}) {
		return strings.Contains(utils.NormalizeQuery(text), query)
	}

	return slices.ContainsFunc(words, func(word string) bool {
		return word == query || (!strict && strings.Contains(word, query))
	})
}

// hasFullWords checks if the words that are in part of a query are all in a text.
func hasFullWords(words []string, query string) bool {
	for _, word := range utils.Words(query, modelMinWordLength) {
		if !slices.Contains(words, word) {
			return false
		}
	}

	return true
}

// TestSearchMatchesModel makes random changes to a cache, and compares the search results with the model.
func TestSearchMatchesModel(t *testing.T) {
	for seed := range int64(20) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			var (
				random = rand.New(rand.NewSource(seed))
				cache  = newCache(t)
				data   = model{}
			)

			for range 400 {
				changeRandomKey(t, random, cache, data)
				compareWithModel(t, cache, data, randomText(random, 1+random.Intn(3)), random.Intn(2) == 0)
			}
		})
	}
}

// changeRandomKey deletes a key if it's in the cache, and sets it otherwise.
func changeRandomKey(t *testing.T, random *rand.Rand, cache *hermes.Cache, data model) {
	t.Helper()

	key := fmt.Sprintf("key%d", random.Intn(300))
	if _, ok := data[key]; ok {
		cache.Delete(key)
		delete(data, key)

		return
	}

	data[key] = randomText(random, random.Intn(8))
	set(t, cache, key, data[key])
}

func randomText(random *rand.Rand, length int) string {
	words := make([]string, length)
	for i := range words {
		words[i] = modelWords[random.Intn(len(modelWords))]
	}

	return strings.Join(words, " ")
}

func compareWithModel(t *testing.T, cache *hermes.Cache, data model, query string, strict bool) {
	t.Helper()

	all, err := cache.Search(hermes.SearchParams{Query: query, Strict: strict, Limit: modelNoLimit})
	if err != nil {
		t.Fatal(err)
	}

	if got, want := ids(all), data.search(query, strict); !slices.Equal(got, want) {
		t.Errorf("Search(%q, strict=%t) = %v, want %v", query, strict, got, want)
	}

	// The results with a limit are the first ones without a limit
	limit := 1 + len(all)/2 //nolint:mnd // about half of them

	limited, err := cache.Search(hermes.SearchParams{Query: query, Strict: strict, Limit: limit})
	if err != nil {
		t.Fatal(err)
	}

	if !slices.EqualFunc(limited, all[:min(limit, len(all))], maps.Equal) {
		t.Errorf("Search(%q, limit=%d) isn't the start of the results without a limit", query, limit)
	}
}

// TestMemoryDoesNotGrow replaces all of the data multiple times. The words are different every
// time, so the memory would keep growing if anything was left behind.
func TestMemoryDoesNotGrow(t *testing.T) {
	const (
		records   = 2000
		rounds    = 20
		maxGrowth = 1.25
	)

	cache := newCache(t)
	replaceData(t, cache, 0, records)

	before := bench.ReadMemory()

	for round := 1; round <= rounds; round++ {
		replaceData(t, cache, round, records)
	}

	after := bench.ReadMemory()
	if float64(after.Bytes) > float64(before.Bytes)*maxGrowth {
		t.Errorf("the heap grew from %d to %d bytes", before.Bytes, after.Bytes)
	}

	runtime.KeepAlive(cache)
}

// replaceData overwrites every key with new words.
func replaceData(t *testing.T, cache *hermes.Cache, round int, records int) {
	t.Helper()

	for i := range records {
		key := fmt.Sprint(i)
		cache.Delete(key)
		set(t, cache, key, fmt.Sprintf("shared round%d-record%d another%dword%d", round, i, i, round))
	}
}

// TestDeleteReleasesMemory checks that an empty cache doesn't use any memory, whether the keys were deleted or cleaned.
func TestDeleteReleasesMemory(t *testing.T) {
	const (
		records  = 20000
		maxBytes = 128 * 1024
	)

	for name, empty := range map[string]func(*hermes.Cache){
		"Delete": func(cache *hermes.Cache) {
			for i := range records {
				cache.Delete(fmt.Sprint(i))
			}
		},
		"Clean": (*hermes.Cache).Clean,
	} {
		t.Run(name, func(t *testing.T) {
			cache, used := bench.Retained(func() *hermes.Cache {
				cache := newCache(t)
				replaceData(t, cache, 0, records)
				empty(cache)

				return cache
			})

			if used.Bytes > maxBytes {
				t.Errorf("the empty cache uses %d bytes", used.Bytes)
			}

			runtime.KeepAlive(cache)
		})
	}
}

// FuzzSearch compares the search results for any text and query with the model.
func FuzzSearch(f *testing.F) {
	f.Add("Intro to Computer Science", "microcomputer science", "computer science", false)
	f.Add("caf\u00e9\u00a0\u0130stanbul", "art,design", "ART,design", true)
	f.Add("++ courses", "cour", "++ cour", false)
	f.Add("a\nb", "\xff", "\xff", false)

	f.Fuzz(func(t *testing.T, first string, second string, query string, strict bool) {
		if len(utils.NormalizeQuery(query)) == 0 {
			t.Skip()
		}

		data := model{"id0": first, "id1": second}
		cache := newCache(t, first, second)

		results, err := cache.Search(hermes.SearchParams{Query: query, Strict: strict})
		if err != nil {
			t.Fatal(err)
		}

		if got, want := ids(results), data.search(query, strict); !slices.Equal(got, want) {
			t.Errorf("Search(%q, strict=%t) in %q and %q = %v, want %v", query, strict, first, second, got, want)
		}
	})
}
