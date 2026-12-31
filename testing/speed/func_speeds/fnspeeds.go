package main

import (
	"fmt"
	"time"

	hermes "github.com/realTristan/hermes"
)

const (
	firstKey      string = "user_id"
	secondKey     string = "user_id2"
	searchQuery   string = "tristan"
	searchLimit   int    = 100
	minWordLength int    = 3
	userAge       int    = 17
)

func main() {
	var cache *hermes.Cache = hermes.InitCache()

	// Initialize the FT cache
	if err := cache.FTInit(-1, -1, minWordLength); err != nil {
		fmt.Println(err)
	}

	duration("Set", func() {
		set(cache)
	})

	duration("Get", func() {
		fmt.Println(cache.Get(firstKey))
	})

	duration("Search", func() {
		search(cache)
	})

	duration("Delete", func() {
		cache.Delete(firstKey)
	})

	duration("Search", func() {
		search(cache)
	})
}

// Set two values, using both of the ways to create a full-text value
func set(cache *hermes.Cache) {
	var err error = cache.Set(firstKey, map[string]any{
		"name": cache.WithFT("tristan1"),
		"age":  userAge,
	})
	if err != nil {
		fmt.Println(err)
	}

	err = cache.Set(secondKey, map[string]any{
		"name": map[string]any{
			"$hermes.full_text": true,
			"$hermes.value":     "tristan2",
		},
		"age": userAge,
	})
	if err != nil {
		fmt.Println(err)
	}
}

// Search for a word, and print the results
func search(cache *hermes.Cache) {
	results, err := cache.SearchOneWord(hermes.SearchParams{
		Query:  searchQuery,
		Limit:  searchLimit,
		Strict: false,
	})
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(results)
}

// Track the duration of a function
func duration(key string, f func()) {
	var start time.Time = time.Now()

	f()

	fmt.Printf("\nExecution Duration for %s: %s\n", key, time.Since(start))
}
