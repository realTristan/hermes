package hermes_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"testing"

	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/internal/bench"
	utils "github.com/realTristan/hermes/utils"
)

const datasetPath = "testing/data/data_hash.json"

// loadDataset initializes a cache with the repository's course dataset.
func loadDataset(tb testing.TB) *hermes.Cache {
	tb.Helper()

	cache := hermes.InitCache()
	if err := cache.FTInitWithJson(datasetPath, -1, -1, 3); err != nil {
		tb.Fatal(err)
	}

	return cache
}

func BenchmarkSearch(b *testing.B) {
	cache := loadDataset(b)
	for _, sp := range []hermes.SearchParams{
		{Query: "computer", Limit: 100, Strict: false},
		{Query: "computer", Limit: 100, Strict: true},
		{Query: "computer science", Limit: 100, Strict: false},
	} {
		b.Run(fmt.Sprintf("query=%s/strict=%t", sp.Query, sp.Strict), func(b *testing.B) {
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				if res, err := cache.Search(sp); err != nil || len(res) == 0 {
					b.Fatal(len(res), err)
				}
			}
		})
	}
}

// BenchmarkSearchNoMatch scans every indexed word without reaching the limit.
func BenchmarkSearchNoMatch(b *testing.B) {
	cache := loadDataset(b)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if _, err := cache.Search(hermes.SearchParams{Query: "zzzz", Limit: 100}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSearchWithKey(b *testing.B) {
	cache := loadDataset(b)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if _, err := cache.SearchWithKey(hermes.SearchParams{Query: "computer", Key: "description", Limit: 100}); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkScan searches without an index, to compare it with BenchmarkSearch.
func BenchmarkScan(b *testing.B) {
	data, err := utils.ReadJson[map[string]map[string]any](datasetPath)
	if err != nil {
		b.Fatal(err)
	}

	items := slices.Collect(maps.Values(data))

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if bench.Scan(items, "computer") == 0 {
			b.Fatal("no results")
		}
	}
}

// BenchmarkSetDelete adds and removes one record in a cache that already
// holds the full dataset.
func BenchmarkSetDelete(b *testing.B) {
	cache := loadDataset(b)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("bench_%d", i)
		if err := cache.Set(key, map[string]any{"name": cache.WithFT("tristan simpson")}); err != nil {
			b.Fatal(err)
		}

		cache.Delete(key)
	}
}

func BenchmarkFTInit(b *testing.B) {
	raw, err := os.ReadFile(datasetPath)
	if err != nil {
		b.Fatal(err)
	}

	for i := 0; i < b.N; i++ {
		b.StopTimer()

		var data map[string]map[string]any
		if err := json.Unmarshal(raw, &data); err != nil {
			b.Fatal(err)
		}

		b.StartTimer()

		if err := hermes.InitCache().FTInitWithMap(data, -1, -1, 3); err != nil {
			b.Fatal(err)
		}
	}
}
