package main

import (
	"fmt"
	"log"
	"time"

	hermes "github.com/realTristan/hermes/nocache"
)

// The settings for the search
const (
	dataPath      string = "../../../testing/data/data_array.json"
	minWordLength int    = 3
	searchLimit   int    = 100
)

// Main function
func main() {
	// Initialize the full text
	ft, err := hermes.InitWithJson(dataPath, minWordLength)
	if err != nil {
		log.Fatal(err)
	}

	search(ft)
	searchWithKey(ft)
}

// Search for a word in the cache
func search(ft *hermes.FullText) {
	var start time.Time = time.Now()

	res, err := ft.Search(hermes.SearchParams{
		Query:  "computer",
		Limit:  searchLimit,
		Strict: false,
	})
	if err != nil {
		log.Fatal(err)
	}

	printResults(res, start)
}

// Search in values with key
func searchWithKey(ft *hermes.FullText) {
	var start time.Time = time.Now()

	res, err := ft.SearchWithKey("CS", "title", searchLimit)
	if err != nil {
		log.Fatal(err)
	}

	printResults(res, start)
}

// Print the amount of results and the duration
func printResults(res []map[string]any, start time.Time) {
	fmt.Printf("\nFound %v results in %v", len(res), time.Since(start))
}
