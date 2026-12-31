package nocache_test

import (
	"runtime"
	"testing"

	"github.com/realTristan/hermes/internal/bench"
	hermes "github.com/realTristan/hermes/nocache"
	utils "github.com/realTristan/hermes/utils"
)

// BenchmarkMemory measures the memory that the dataset uses once it's loaded. The
// index is everything except for the records.
func BenchmarkMemory(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ft, total := bench.Retained(func() *hermes.FullText {
			return loadDataset(b)
		})

		records, recordsOnly := bench.Retained(func() []map[string]any {
			return loadRecords(b)
		})

		index := total.Sub(recordsOnly)
		b.ReportMetric(float64(total.Bytes), "heap-B")
		b.ReportMetric(float64(total.Objects), "heap-objects")
		b.ReportMetric(float64(index.Bytes), "index-B")
		b.ReportMetric(float64(total.Bytes)/float64(len(records)), "heap-B/record")

		runtime.KeepAlive(ft)
		runtime.KeepAlive(records)
	}
}

// BenchmarkPeakMemory measures how much the heap grows by while the dataset is loading.
func BenchmarkPeakMemory(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var ft *hermes.FullText

		peak := bench.Peak(func() {
			ft = loadDataset(b)
		})

		b.ReportMetric(float64(peak), "peak-B")
		runtime.KeepAlive(ft)
	}
}

// loadRecords loads the records from the dataset without indexing them.
func loadRecords(tb testing.TB) []map[string]any {
	tb.Helper()

	records, err := utils.ReadJson[[]map[string]any](datasetPath)
	if err != nil {
		tb.Fatal(err)
	}

	for _, record := range records {
		for key, value := range record {
			if _, ok := value.(map[string]any); ok {
				record[key] = hermes.WFTGetValueFromMap(value)
			}
		}
	}

	return records
}
