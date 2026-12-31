package hermes_test

import (
	"runtime"
	"testing"

	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/internal/bench"
)

// BenchmarkMemory measures the memory that the dataset uses once it's loaded. The
// index is everything that is freed by cleaning the full-text cache.
func BenchmarkMemory(b *testing.B) {
	for i := 0; i < b.N; i++ {
		cache, total := bench.Retained(func() *hermes.Cache {
			return loadDataset(b)
		})

		entries, entriesOnly := bench.Retained(func() *hermes.Cache {
			return loadEntries(b)
		})

		words, err := cache.FTStorageLength()
		if err != nil {
			b.Fatal(err)
		}

		index := total.Sub(entriesOnly)
		b.ReportMetric(float64(total.Bytes), "heap-B")
		b.ReportMetric(float64(total.Objects), "heap-objects")
		b.ReportMetric(float64(index.Bytes), "index-B")
		b.ReportMetric(float64(index.Bytes)/float64(words), "index-B/word")
		b.ReportMetric(float64(total.Bytes)/float64(cache.Length()), "heap-B/record")

		runtime.KeepAlive(cache)
		runtime.KeepAlive(entries)
	}
}

// BenchmarkPeakMemory measures how much the heap grows by while the dataset is loading.
func BenchmarkPeakMemory(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var cache *hermes.Cache

		peak := bench.Peak(func() {
			cache = loadDataset(b)
		})

		b.ReportMetric(float64(peak), "peak-B")
		runtime.KeepAlive(cache)
	}
}

// loadEntries loads the dataset, and only keeps the cache entries.
func loadEntries(tb testing.TB) *hermes.Cache {
	tb.Helper()

	cache := loadDataset(tb)
	if err := cache.FTClean(); err != nil {
		tb.Fatal(err)
	}

	return cache
}
