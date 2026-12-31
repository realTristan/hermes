// Package bench contains the parts that the speed tests have in common.
package bench

import (
	"fmt"
	"strings"
	"time"
)

// Runs is how many times each search is measured.
const Runs int = 100

// valueKey is the key of the text in a full-text map.
const valueKey string = "$hermes.value"

// Measure runs a function multiple times, and prints the average duration
func Measure(name string, f func()) {
	var total time.Duration

	for i := 0; i < Runs; i++ {
		var start time.Time = time.Now()

		f()

		total += time.Since(start)
	}

	printAverage(name, total)
}

// Print the average duration of all the runs
func printAverage(name string, total time.Duration) {
	var (
		averageNanos  float64 = float64(total.Nanoseconds()) / float64(Runs)
		averageMillis float64 = averageNanos / float64(time.Millisecond)
	)

	fmt.Println(name+": Average time is: ", averageNanos, "ns or", averageMillis, "ms")
}

// BasicSearch checks every full-text value without using an index, and returns how many contain the query
func BasicSearch(items []map[string]any, query string) int {
	var results int = 0

	for _, item := range items {
		for _, value := range item {
			if containsQuery(value, query) {
				results++
			}
		}
	}

	return results
}

// Check if a value is a full-text map that contains the query
func containsQuery(value any, query string) bool {
	data, ok := value.(map[string]any)
	if !ok {
		return false
	}

	text, ok := data[valueKey].(string)

	return ok && strings.Contains(strings.ToLower(text), strings.ToLower(query))
}
