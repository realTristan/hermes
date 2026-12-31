package nocache_test

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	hermes "github.com/realTristan/hermes/nocache"
)

const datasetPath = "../testing/data/data_array.json"

// loadDataset initializes the full-text index with the repository's course dataset.
func loadDataset(tb testing.TB) *hermes.FullText {
	tb.Helper()

	ft, err := hermes.InitWithJson(datasetPath, 3)
	if err != nil {
		tb.Fatal(err)
	}

	return ft
}

func BenchmarkSearch(b *testing.B) {
	ft := loadDataset(b)
	for _, sp := range []hermes.SearchParams{
		{Query: "computer", Limit: 100, Strict: false},
		{Query: "computer", Limit: 100, Strict: true},
		{Query: "computer science", Limit: 100, Strict: false},
	} {
		b.Run(fmt.Sprintf("query=%s/strict=%t", sp.Query, sp.Strict), func(b *testing.B) {
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				if res, err := ft.Search(sp); err != nil || len(res) == 0 {
					b.Fatal(len(res), err)
				}
			}
		})
	}
}

// BenchmarkSearchNoMatch scans every indexed word without reaching the limit.
func BenchmarkSearchNoMatch(b *testing.B) {
	ft := loadDataset(b)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if _, err := ft.Search(hermes.SearchParams{Query: "zzzz", Limit: 100}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkInit(b *testing.B) {
	raw, err := os.ReadFile(datasetPath)
	if err != nil {
		b.Fatal(err)
	}

	for i := 0; i < b.N; i++ {
		b.StopTimer()

		var data []map[string]any
		if err := json.Unmarshal(raw, &data); err != nil {
			b.Fatal(err)
		}

		b.StartTimer()

		if _, err := hermes.InitWithMapSlice(data, 3); err != nil {
			b.Fatal(err)
		}
	}
}
