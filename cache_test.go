package hermes_test

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"

	hermes "github.com/realTristan/hermes"
)

// newCache returns a cache with an initialized full-text index. Each value is
// stored using the key id0, id1, etc. in the full-text field "name".
func newCache(t *testing.T, values ...string) *hermes.Cache {
	t.Helper()

	cache := hermes.InitCache()
	if err := cache.FTInit(-1, -1, 3); err != nil {
		t.Fatal(err)
	}

	for i, value := range values {
		set(t, cache, fmt.Sprintf("id%d", i), value)
	}

	return cache
}

func set(t *testing.T, cache *hermes.Cache, key string, name string) {
	t.Helper()

	if err := cache.Set(key, map[string]any{"id": key, "name": cache.WithFT(name)}); err != nil {
		t.Fatal(err)
	}
}

// ids returns the sorted ids of the search results. Results that aren't in the
// cache anymore show up as "<nil>".
func ids(results []map[string]any) []string {
	res := []string{}
	for _, r := range results {
		res = append(res, fmt.Sprint(r["id"]))
	}

	sort.Strings(res)

	return res
}

func assertSearch(t *testing.T, cache *hermes.Cache, sp hermes.SearchParams, want ...string) {
	t.Helper()

	res, err := cache.Search(sp)
	if err != nil {
		t.Fatalf("Search(%q): %v", sp.Query, err)
	}

	if got := ids(res); !reflect.DeepEqual(got, append([]string{}, want...)) {
		t.Errorf("Search(%q, strict=%t) = %v, want %v", sp.Query, sp.Strict, got, want)
	}
}

func TestSearch(t *testing.T) {
	cache := newCache(t,
		"Tristan Simpson",          // id0
		"Computer Science",         // id1
		"Intro to computer design", // id2
		"The microcomputer",        // id3
		"CS135 for beginners",      // id4
		"Café in Montréal",         // id5
		"A Computer  Science club", // id6: two spaces
		"Set of a kind",            // id7
	)

	tests := []struct {
		name   string
		query  string
		strict bool
		want   []string
	}{
		{"one word", "tristan", false, []string{"id0"}},
		{"case insensitive", "TRISTAN", true, []string{"id0"}},
		{"prefix", "comp", false, []string{"id1", "id2", "id3", "id6"}},
		{"suffix", "simpson", false, []string{"id0"}},
		{"suffix of a longer word", "computer", false, []string{"id1", "id2", "id3", "id6"}},
		{"strict", "computer", true, []string{"id1", "id2", "id6"}},
		{"strict doesn't match part of a word", "comp", true, nil},
		{"surrounding whitespace", "  tristan ", false, []string{"id0"}},
		{"surrounding whitespace, strict", " tristan ", true, []string{"id0"}},
		{"digits", "cs135", false, []string{"id4"}},
		{"digits, strict", "cs135", true, []string{"id4"}},
		{"unicode", "café", true, []string{"id5"}},
		{"unicode phrase", "CAFÉ in", false, []string{"id5"}},
		{"phrase", "computer science", false, []string{"id1", "id6"}},
		{"phrase with extra whitespace", " computer   science", false, []string{"id1", "id6"}},
		{"phrase with a partial last word", "computer sci", false, []string{"id1", "id6"}},
		{"phrase where the first word has one entry", "tristan smith", false, nil},
		{"phrase where a middle word has one entry", "computer tristan science", false, nil},
		{"phrase starting with a short word", "to computer", false, []string{"id2"}},
		{"phrase with only short words", "of a kind", false, []string{"id7"}},
		{"phrase with an unknown first word", "unknown science", false, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertSearch(t, cache, hermes.SearchParams{Query: test.query, Limit: 100, Strict: test.strict}, test.want...)
		})
	}
}

// TestSearchFirstWord checks that the first word of a phrase has to be a full word, no matter how
// many entries contain the other words.
func TestSearchFirstWord(t *testing.T) {
	phrase := hermes.SearchParams{Query: "computer science club", Limit: 100}

	assertSearch(t, newCache(t, "microcomputer science club", "computer"), phrase)
	assertSearch(t, newCache(t, "microcomputer science club", "computer", "computer", "computer"), phrase)
	assertSearch(t, newCache(t, "computer science club", "computer", "computer", "computer"), phrase, "id0")
}

func TestSearchInvalidParams(t *testing.T) {
	cache := newCache(t, "tristan simpson")

	searches := map[string]func(hermes.SearchParams) ([]map[string]any, error){
		"Search":        cache.Search,
		"SearchOneWord": cache.SearchOneWord,
		"SearchValues":  cache.SearchValues,
		"SearchWithKey": cache.SearchWithKey,
	}
	for name, search := range searches {
		if _, err := search(hermes.SearchParams{Query: "", Key: "name", Limit: 10}); err == nil {
			t.Errorf("%s: expected an error for an empty query", name)
		}

		if _, err := search(hermes.SearchParams{Query: "tristan", Key: "name", Limit: -1}); err == nil {
			t.Errorf("%s: expected an error for a negative limit", name)
		}
		// No limit means that the default is used
		if res, err := search(hermes.SearchParams{Query: "tristan", Key: "name"}); err != nil || len(res) != 1 {
			t.Errorf("%s: got %v, %v without a limit", name, res, err)
		}
	}

	for _, name := range []string{"Search", "SearchOneWord"} {
		if _, err := searches[name](hermes.SearchParams{Query: "  ", Limit: 10}); err == nil {
			t.Errorf("%s: expected an error for a blank query", name)
		}
	}
}

func TestSearchLimit(t *testing.T) {
	cache := hermes.InitCache()
	if err := cache.FTInit(-1, -1, 3); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 20; i++ {
		// The query is in more than one field, but should only be returned once
		if err := cache.Set(fmt.Sprintf("id%d", i), map[string]any{
			"id":    fmt.Sprintf("id%d", i),
			"name":  cache.WithFT("computer science"),
			"about": cache.WithFT("about computer science"),
		}); err != nil {
			t.Fatal(err)
		}
	}

	searches := map[string]func(limit int) ([]map[string]any, error){
		"one word": func(limit int) ([]map[string]any, error) {
			return cache.Search(hermes.SearchParams{Query: "comp", Limit: limit})
		},
		"one word strict": func(limit int) ([]map[string]any, error) {
			return cache.Search(hermes.SearchParams{Query: "computer", Limit: limit, Strict: true})
		},
		"phrase": func(limit int) ([]map[string]any, error) {
			return cache.Search(hermes.SearchParams{Query: "computer science", Limit: limit})
		},
		"values": func(limit int) ([]map[string]any, error) {
			return cache.SearchValues(hermes.SearchParams{Query: "computer", Limit: limit, Schema: map[string]bool{"name": true, "about": true}})
		},
		"with key": func(limit int) ([]map[string]any, error) {
			return cache.SearchWithKey(hermes.SearchParams{Query: "computer", Limit: limit, Key: "name"})
		},
	}
	for name, search := range searches {
		for limit, want := range map[int]int{5: 5, 20: 20, 100: 20} {
			res, err := search(limit)
			if err != nil {
				t.Fatal(err)
			}

			if len(res) != want || countUnique(res) != want {
				t.Errorf("%s, limit %d: got %d results (%d unique), want %d", name, limit, len(res), countUnique(res), want)
			}
		}
	}
}

// countUnique returns the number of different entries in the search results.
func countUnique(results []map[string]any) int {
	seen := map[string]bool{}
	for _, id := range ids(results) {
		seen[id] = true
	}

	return len(seen)
}

func TestSearchValuesSchema(t *testing.T) {
	cache := hermes.InitCache()
	_ = cache.Set("a", map[string]any{"id": "a", "name": "tristan", "city": "toronto"})
	_ = cache.Set("b", map[string]any{"id": "b", "name": "toronto", "city": "waterloo"})

	for _, test := range []struct {
		schema map[string]bool
		want   []string
	}{
		{nil, []string{"a", "b"}},
		{map[string]bool{"name": true}, []string{"b"}},
		{map[string]bool{"name": false, "city": true}, []string{"a"}},
	} {
		res, err := cache.SearchValues(hermes.SearchParams{Query: "Toronto", Schema: test.schema, Limit: 10})
		if got := ids(res); err != nil || !reflect.DeepEqual(got, test.want) {
			t.Errorf("schema %v: got %v, %v, want %v", test.schema, got, err, test.want)
		}
	}

	// SearchWithKey only looks at the values of the provided key
	res, err := cache.SearchWithKey(hermes.SearchParams{Query: "toronto", Key: "city", Limit: 10})
	if got := ids(res); err != nil || !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("SearchWithKey: got %v, %v, want [a]", got, err)
	}
}

func TestDelete(t *testing.T) {
	cache := newCache(t, "shared alpha", "shared bravo", "shared charlie")
	cache.Delete("id0")

	// The words of the other keys have to stay in the index
	assertSearch(t, cache, hermes.SearchParams{Query: "alpha", Limit: 10})
	assertSearch(t, cache, hermes.SearchParams{Query: "bravo", Limit: 10}, "id1")
	assertSearch(t, cache, hermes.SearchParams{Query: "shared", Limit: 10}, "id1", "id2")
	assertSearch(t, cache, hermes.SearchParams{Query: "shared", Limit: 10, Strict: true}, "id1", "id2")

	if length, _ := cache.FTStorageLength(); length != 3 {
		t.Errorf("storage has %d words, want 3", length)
	}

	// Set the same key again
	set(t, cache, "id0", "shared delta")
	assertSearch(t, cache, hermes.SearchParams{Query: "delta", Limit: 10}, "id0")
	assertSearch(t, cache, hermes.SearchParams{Query: "alpha", Limit: 10})
	assertSearch(t, cache, hermes.SearchParams{Query: "shared", Limit: 10}, "id0", "id1", "id2")

	// Deleting everything, including a key that doesn't exist, leaves nothing behind
	for _, key := range []string{"id0", "id1", "id2", "id3"} {
		cache.Delete(key)
	}

	if length, _ := cache.FTStorageLength(); length != 0 || cache.Length() != 0 {
		t.Errorf("%d words and %d keys left", length, cache.Length())
	}
}

func TestSetDoesNotChangeInput(t *testing.T) {
	cache := newCache(t)

	value := map[string]any{"id": "shared", "name": cache.WithFT("tristan")}

	for _, key := range []string{"a", "b"} {
		if err := cache.Set(key, value); err != nil {
			t.Fatal(err)
		}
	}
	// Both have to be in the index, even though they came from the same map
	assertSearch(t, cache, hermes.SearchParams{Query: "tristan", Limit: 10}, "shared", "shared")

	// Changing the map afterwards doesn't change the cache
	value["id"] = "changed"

	if got := cache.Get("a")["id"]; got != "shared" {
		t.Errorf("got %v", got)
	}

	if err := cache.Set("a", value); err == nil {
		t.Error("expected an error for an existing key")
	}
}

func TestSetFailureIsRolledBack(t *testing.T) {
	cache := hermes.InitCache()
	if err := cache.FTInit(3, -1, 3); err != nil {
		t.Fatal(err)
	}

	set(t, cache, "a", "alpha")

	if err := cache.Set("b", map[string]any{"id": "b", "name": cache.WithFT("alpha bravo charlie delta foxtrot")}); err == nil {
		t.Fatal("expected the storage limit to be reached")
	}

	if cache.Exists("b") {
		t.Error("the failed key is in the cache")
	}

	if length, _ := cache.FTStorageLength(); length != 1 {
		t.Errorf("storage has %d words, want 1", length)
	}

	set(t, cache, "c", "echo")
	assertSearch(t, cache, hermes.SearchParams{Query: "alpha", Limit: 10}, "a")
	assertSearch(t, cache, hermes.SearchParams{Query: "bravo", Limit: 10})
	assertSearch(t, cache, hermes.SearchParams{Query: "echo", Limit: 10}, "c")
}

func TestStorageLimits(t *testing.T) {
	for _, test := range []struct {
		maxSize, maxBytes int
		value             string
		ok                bool
	}{
		{2, -1, "alpha bravo", true},
		{2, -1, "alpha bravo alpha bravo", true},
		{1, -1, "alpha bravo", false},
		{0, 0, "alpha bravo", true},
		{-1, 1000, "alpha bravo", true},
		{-1, 40, "alpha bravo charlie delta echo", false},
	} {
		cache := hermes.InitCache()
		if err := cache.FTInit(test.maxSize, test.maxBytes, 3); err != nil {
			t.Fatal(err)
		}

		err := cache.Set("a", map[string]any{"name": cache.WithFT(test.value)})
		if (err == nil) != test.ok {
			t.Errorf("%+v: got error %v", test, err)
		}
	}
}

func TestSetLimits(t *testing.T) {
	cache := newCache(t, "alpha bravo charlie")
	for _, test := range []struct {
		name string
		set  func(int) error
	}{{"FTSetMaxSize", cache.FTSetMaxSize}, {"FTSetMaxBytes", cache.FTSetMaxBytes}} {
		if err := test.set(2); err == nil {
			t.Errorf("%s(2): expected an error", test.name)
		}

		if err := test.set(1000); err != nil {
			t.Errorf("%s(1000): %v", test.name, err)
		}
		// Remove the limit
		if err := test.set(-1); err != nil {
			t.Errorf("%s(-1): %v", test.name, err)
		}
	}
}

func TestFTInitFailureCanBeRetried(t *testing.T) {
	cache := hermes.InitCache()
	set(t, cache, "a", "alpha bravo charlie")

	if err := cache.FTInit(1, -1, 3); err == nil || cache.FTIsInitialized() {
		t.Fatalf("expected the storage limit to be reached, got %v", err)
	}

	if err := cache.FTInit(-1, -1, 3); err != nil {
		t.Fatal(err)
	}

	assertSearch(t, cache, hermes.SearchParams{Query: "alpha", Limit: 10}, "a")

	if got := cache.Get("a")["name"]; got != "alpha bravo charlie" {
		t.Errorf("name is %v", got)
	}
}

func TestFTInitWithMap(t *testing.T) {
	// Without any data
	cache := hermes.InitCache()
	if err := cache.FTInitWithMap(nil, -1, -1, 3); err != nil {
		t.Fatal(err)
	}

	set(t, cache, "a", "alpha")

	// With data that's already in the cache
	cache = hermes.InitCache()
	set(t, cache, "a", "alpha")

	data := map[string]map[string]any{"b": {"id": "b", "name": cache.WithFT("bravo")}, "c": {"empty": cache.WithFT("")}}
	if err := cache.FTInitWithMap(data, -1, -1, 3); err != nil {
		t.Fatal(err)
	}

	if _, ok := data["b"]["name"].(*hermes.WFT); !ok || len(data) != 2 {
		t.Errorf("the provided map was changed: %v", data)
	}

	assertSearch(t, cache, hermes.SearchParams{Query: "alpha", Limit: 10}, "a")
	assertSearch(t, cache, hermes.SearchParams{Query: "bravo", Limit: 10}, "b")

	if got := cache.Get("c")["empty"]; got != "" {
		t.Errorf("empty full-text value is %#v", got)
	}

	// With keys that already exist
	cache = hermes.InitCache()
	set(t, cache, "b", "bravo")

	if err := cache.FTInitWithMap(data, -1, -1, 3); err == nil {
		t.Error("expected an error for an existing key")
	}
}

func TestFTSetMinWordLength(t *testing.T) {
	cache := newCache(t, "an apple tree", "one plum")

	// "an" and "one" are too short
	if err := cache.FTSetMinWordLength(4); err != nil {
		t.Fatal(err)
	}

	assertSearch(t, cache, hermes.SearchParams{Query: "apple", Limit: 10}, "id0")
	assertSearch(t, cache, hermes.SearchParams{Query: "one", Limit: 10, Strict: true})

	// Everything gets stored
	if err := cache.FTSetMinWordLength(1); err != nil {
		t.Fatal(err)
	}

	assertSearch(t, cache, hermes.SearchParams{Query: "an", Limit: 10, Strict: true}, "id0")
	assertSearch(t, cache, hermes.SearchParams{Query: "one", Limit: 10, Strict: true}, "id1")

	// The other limits don't change
	if err := cache.FTSetMaxSize(5); err != nil {
		t.Fatal(err)
	}

	if err := cache.FTSetMinWordLength(4); err != nil {
		t.Fatal(err)
	}

	set(t, cache, "c", "maple birch")

	if err := cache.Set("d", map[string]any{"name": cache.WithFT("spruce")}); err == nil {
		t.Error("expected the storage limit to be reached")
	}
}

func TestFTSequenceIndices(t *testing.T) {
	// Not initialized
	hermes.InitCache().FTSequenceIndices()

	cache := newCache(t, "shared alpha", "shared bravo", "shared charlie", "shared delta")
	cache.Delete("id1")
	cache.FTSequenceIndices()
	set(t, cache, "id4", "shared echo")

	assertSearch(t, cache, hermes.SearchParams{Query: "shared", Limit: 10}, "id0", "id2", "id3", "id4")
	assertSearch(t, cache, hermes.SearchParams{Query: "charlie", Limit: 10}, "id2")
	assertSearch(t, cache, hermes.SearchParams{Query: "echo", Limit: 10}, "id4")
	cache.Delete("id2")
	assertSearch(t, cache, hermes.SearchParams{Query: "shared", Limit: 10}, "id0", "id3", "id4")
}

// TestCacheWithoutFullText checks the functions that don't need the full-text index.
func TestCacheWithoutFullText(t *testing.T) {
	cache := hermes.InitCache()
	set(t, cache, "a", "first")
	set(t, cache, "b", "second")

	keys := cache.Keys()
	sort.Strings(keys)

	if want := []string{"a", "b"}; !reflect.DeepEqual(keys, want) || cache.Length() != len(want) {
		t.Errorf("Keys() = %v, Length() = %d, want %v", keys, cache.Length(), want)
	}

	if got := ids(cache.Values()); !reflect.DeepEqual(got, keys) {
		t.Errorf("Values() = %v", got)
	}

	entries := cache.Entries()
	if len(entries) != len(keys) || !reflect.DeepEqual(entries["a"], cache.Get("a")) {
		t.Errorf("Entries() = %v", entries)
	}

	// The map is a copy, so this doesn't change the cache
	delete(entries, "a")

	if !cache.Exists("a") || cache.Exists("c") || cache.Get("c") != nil {
		t.Error("the wrong keys exist")
	}
}

func TestClean(t *testing.T) {
	cache := newCache(t, "alpha")
	if err := cache.FTClean(); err != nil {
		t.Fatal(err)
	}

	assertSearch(t, cache, hermes.SearchParams{Query: "alpha", Limit: 10})

	if !cache.Exists("id0") {
		t.Error("FTClean removed the data")
	}

	cache.Clean()

	if cache.Length() != 0 {
		t.Error("Clean didn't remove the data")
	}

	set(t, cache, "id0", "bravo")
	assertSearch(t, cache, hermes.SearchParams{Query: "bravo", Limit: 10}, "id0")
}

func TestFTStorageIsACopy(t *testing.T) {
	cache := newCache(t, "shared alpha", "shared bravo")

	storage, err := cache.FTStorage()
	if err != nil {
		t.Fatal(err)
	}

	storage["shared"].([]int)[0] = 100
	delete(storage, "alpha")
	assertSearch(t, cache, hermes.SearchParams{Query: "alpha", Limit: 10}, "id0")
	assertSearch(t, cache, hermes.SearchParams{Query: "shared", Limit: 10}, "id0", "id1")
}

// TestSearchOrder makes sure that loading the same data
// twice returns the same results in the same order.
func TestSearchOrder(t *testing.T) {
	params := hermes.SearchParams{Query: "comp", Limit: 25}

	first, err := loadDataset(t).Search(params)
	if err != nil {
		t.Fatal(err)
	}

	second, err := loadDataset(t).Search(params)
	if err != nil || !reflect.DeepEqual(first, second) {
		t.Errorf("results are different (%v)", err)
	}
}

// TestSearchDataset compares the search results with checking every value in the dataset.
func TestSearchDataset(t *testing.T) {
	cache := loadDataset(t)

	for _, query := range []string{"computer", "actuarial", "sci", "computer science", "of the", "at least 3b", "actuarial science"} {
		want := countMatches(cache, query)

		res, err := cache.Search(hermes.SearchParams{Query: query, Limit: cache.Length()})
		if err != nil {
			t.Fatal(err)
		}

		if len(res) != want || want == 0 {
			t.Errorf("Search(%q) returned %d results, want %d", query, len(res), want)
		}
	}
}

// countMatches returns the number of entries that a query should find, without using the index.
func countMatches(cache *hermes.Cache, query string) int {
	matches := 0

	for _, item := range cache.Values() {
		if itemMatches(item, query) {
			matches++
		}
	}

	return matches
}

// itemMatches checks if any of the searchable fields in an entry contain a query.
func itemMatches(item map[string]any, query string) bool {
	// A one word query only looks at the full-text fields
	isPhrase := strings.Contains(query, " ")

	for field, value := range item {
		if !isPhrase && !isFullTextField(field) {
			continue
		}

		text, _ := value.(string)
		normalized := strings.Join(strings.Fields(strings.ToLower(text)), " ")

		if strings.Contains(normalized, query) {
			return true
		}
	}

	return false
}

// isFullTextField checks if a field from the dataset is a full-text field.
func isFullTextField(field string) bool {
	switch field {
	case "name", "description", "title", "pre_requisites":
		return true
	}

	return false
}

// TestConcurrent uses every function at the same time. Run it using -race.
func TestConcurrent(t *testing.T) {
	cache := hermes.InitCache()
	shared := map[string]any{"id": "shared", "name": cache.WithFT("shared value")}

	// Values that are set before the full-text is initialized
	for i := 0; i < 20; i++ {
		set(t, cache, fmt.Sprintf("before%d", i), "tristan simpson")
	}

	var wg sync.WaitGroup

	for i := 0; i < 8; i++ {
		wg.Go(func() {
			for j := 0; j < 50; j++ {
				key := fmt.Sprintf("%d_%d", i, j)
				_ = cache.Set(key, map[string]any{"id": key, "name": cache.WithFT("tristan simpson " + key)})
				_ = cache.Set(key+"_shared", shared)

				searchAll(cache)
				readAll(cache)
				changeIndex(cache, i, j)

				if j%2 == 0 {
					cache.Delete(key)
				}
			}
		})
	}

	wg.Wait()

	// Everything that's left can be found
	res, err := cache.Search(hermes.SearchParams{Query: "tristan", Strict: true, Limit: cache.Length()})
	if err != nil {
		t.Fatal(err)
	}

	want := 0

	for _, value := range cache.Values() {
		if strings.HasPrefix(fmt.Sprint(value["name"]), "tristan") {
			want++
		}
	}

	if len(res) != want {
		t.Errorf("found %d entries, want %d", len(res), want)
	}
}

// searchAll uses every search function. The results don't matter.
func searchAll(cache *hermes.Cache) {
	_, _ = cache.Search(hermes.SearchParams{Query: "tristan simpson", Limit: 10})
	_, _ = cache.Search(hermes.SearchParams{Query: "simp", Limit: 10})
	_, _ = cache.SearchOneWord(hermes.SearchParams{Query: "tristan", Limit: 10, Strict: true})
	_, _ = cache.SearchValues(hermes.SearchParams{Query: "tristan", Limit: 10})
	_, _ = cache.SearchWithKey(hermes.SearchParams{Query: "tristan", Key: "name", Limit: 10})
}

// readAll reads everything that the cache returns.
func readAll(cache *hermes.Cache) {
	for _, value := range cache.Values() {
		_ = fmt.Sprint(value["name"])
	}

	if storage, err := cache.FTStorage(); err == nil {
		_ = fmt.Sprint(storage)
	}

	if info, err := cache.InfoForTesting(); err == nil {
		_ = fmt.Sprint(info)
	}
}

// changeIndex changes the entire full-text index at some of the steps.
func changeIndex(cache *hermes.Cache, worker int, step int) {
	switch step {
	case 10:
		_ = cache.FTInit(-1, -1, 3)
	case 20:
		cache.FTSequenceIndices()
	case 30:
		_ = cache.FTSetMinWordLength(2 + worker%2)
	case 40:
		if worker == 0 {
			cache.Clean()
		}
	}
}
