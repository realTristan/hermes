// ////////////////////////////////////////////////////////////////////////////
//
// Run Command: go run .
//
// ////////////////////////////////////////////////////////////////////////////
package main

import (
	"fmt"
	"log"
	"time"

	hermes "github.com/realTristan/hermes"
)

// The settings for the search
const (
	dataPath      string = "../../testing/data/data_hash.json"
	minWordLength int    = 3
	searchLimit   int    = 100
)

// Initialize the cache
var cache *hermes.Cache = hermes.InitCache()

func main() {
	// Initialize the full-text cache
	if err := cache.FTInitWithJson(dataPath, -1, -1, minWordLength); err != nil {
		log.Fatal(err)
	}

	// Search for a word in the cache
	var startTime time.Time = time.Now()

	res, err := cache.Search(hermes.SearchParams{
		Query:  "computer",
		Limit:  searchLimit,
		Strict: false,
	})
	if err != nil {
		log.Fatal(err)
	}

	// Print the duration and results
	fmt.Println("Search took", time.Since(startTime))
	fmt.Println("Search results:", len(res))
}
