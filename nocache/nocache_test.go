package nocache_test

import (
	"fmt"
	"reflect"
	"sync"
	"testing"

	hermes "github.com/realTristan/hermes/nocache"
)

// ft returns the map for a full-text value.
func ft(value string) map[string]any {
	return map[string]any{"$hermes.full_text": true, "$hermes.value": value}
}

func ids(results []map[string]any) []string {
	res := []string{}
	for _, r := range results {
		res = append(res, fmt.Sprint(r["id"]))
	}

	return res
}

func testData() []map[string]any {
	return []map[string]any{
		{"id": 0, "name": ft("Tristan Simpson")},
		{"id": 1, "name": ft("Computer Science"), "about": ft("about computer science")},
		{"id": 2, "name": ft("Intro to computer design")},
		{"id": 3, "name": ft("The microcomputer"), "empty": ft("")},
		{"id": 4, "name": ft("CS135 for a beginner"), "city": "computer town"},
		{"id": 5, "name": ft("The student's guide, input/output with C++, non-credit")},
		nil,
	}
}

func TestSearch(t *testing.T) {
	index, err := hermes.InitWithMapSlice(testData(), 3)
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		query  string
		limit  int
		strict bool
		want   []string
	}{
		{"tristan", 10, false, []string{"0"}},
		{" TRISTAN ", 10, true, []string{"0"}},
		{"computer", 10, false, []string{"1", "2", "3"}},
		{"computer", 1, false, []string{"1"}},
		{"computer", 10, true, []string{"1", "2"}},
		{"computer", 1, true, []string{"1"}},
		{"comp", 10, true, []string{}},
		{"cs135", 10, true, []string{"4"}},
		{"computer science", 10, false, []string{"1"}},
		{"computer  sci", 10, false, []string{"1"}},
		{"computer tristan science", 10, false, []string{}},
		{"tristan smith", 10, false, []string{}},
		{"to computer", 10, false, []string{"2"}},
		{"unknown science", 10, false, []string{}},
		{"student's", 10, false, []string{"5"}},
		{"guide,", 10, true, []string{"5"}},
		{"input/out", 10, false, []string{"5"}},
		{"non-", 10, false, []string{"5"}},
		{"-credit", 10, false, []string{"5"}},
		{"uide,", 10, false, []string{"5"}},
		{"c++", 10, false, []string{"5"}},
	} {
		res, err := index.Search(hermes.SearchParams{Query: test.query, Limit: test.limit, Strict: test.strict})
		if got := ids(res); err != nil || !reflect.DeepEqual(got, test.want) {
			t.Errorf("Search(%q, limit=%d, strict=%t) = %v, %v, want %v", test.query, test.limit, test.strict, got, err, test.want)
		}
	}
}

func TestSearchInvalidParams(t *testing.T) {
	index, err := hermes.InitWithMapSlice(testData(), 3)
	if err != nil {
		t.Fatal(err)
	}

	for _, sp := range []hermes.SearchParams{{Query: "", Limit: 1}, {Query: "  ", Limit: 1}, {Query: "a", Limit: 0}, {Query: "a", Limit: -1}} {
		if _, err := index.Search(sp); err == nil {
			t.Errorf("Search(%+v): expected an error", sp)
		}

		if _, err := index.SearchOneWord(sp); err == nil {
			t.Errorf("SearchOneWord(%+v): expected an error", sp)
		}
	}
}

func TestSearchValues(t *testing.T) {
	index, err := hermes.InitWithMapSlice(testData(), 3)
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		schema map[string]bool
		limit  int
		want   []string
	}{
		{nil, 10, []string{"1", "2", "3", "4"}},
		{nil, 2, []string{"1", "2"}},
		{map[string]bool{"name": true, "about": true}, 10, []string{"1", "2", "3"}},
		{map[string]bool{"city": true}, 10, []string{"4"}},
	} {
		res, err := index.SearchValues(hermes.SearchParams{Query: "Computer", Limit: test.limit, Schema: test.schema})
		if got := ids(res); err != nil || !reflect.DeepEqual(got, test.want) {
			t.Errorf("schema %v, limit %d: got %v, %v, want %v", test.schema, test.limit, got, err, test.want)
		}
	}

	res, err := index.SearchWithKey("Computer", "city", 10)
	if got := ids(res); err != nil || !reflect.DeepEqual(got, []string{"4"}) {
		t.Errorf("SearchWithKey: got %v, %v", got, err)
	}
}

func TestInitDoesNotChangeInput(t *testing.T) {
	data := testData()
	for i := 0; i < 2; i++ {
		index, err := hermes.InitWithMapSlice(data, 3)
		if err != nil {
			t.Fatal(err)
		}

		if res, _ := index.Search(hermes.SearchParams{Query: "tristan", Limit: 1}); len(res) != 1 || res[0]["name"] != "Tristan Simpson" {
			t.Errorf("got %v", res)
		}
	}

	if !reflect.DeepEqual(data, testData()) {
		t.Error("the provided data was changed")
	}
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

func TestConcurrent(t *testing.T) {
	index, err := hermes.InitWithMapSlice(testData(), 3)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for _, query := range []string{"computer", "computer science", "to computer"} {
				_, _ = index.Search(hermes.SearchParams{Query: query, Limit: 10})
				_, _ = index.SearchValues(hermes.SearchParams{Query: query, Limit: 10})
			}
		}()
	}

	wg.Wait()
}
