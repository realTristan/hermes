package main

import (
	"fmt"

	hermes "github.com/realTristan/hermes"
)

// The settings for the FT cache
const (
	maxSize       int = -1
	maxBytes      int = -1
	minWordLength int = 3
)

// The limit of search results
const searchLimit int = 100

// The age of the test users
const userAge int = 17

// Initialize a cache with an empty FT cache
func initFTCache() *hermes.Cache {
	var cache *hermes.Cache = hermes.InitCache()
	cache.FTInit(maxSize, maxBytes, minWordLength)

	return cache
}

// Create the data for a user. The name can be a string or a full-text value
func newUser(name any) map[string]any {
	return map[string]any{
		"name": name,
		"age":  userAge,
	}
}

// Create the parameters for a search that isn't strict
func newSearchParams(query string) hermes.SearchParams {
	return hermes.SearchParams{
		Query:  query,
		Limit:  searchLimit,
		Strict: false,
	}
}

// Print the cache info
func printInfo(cache *hermes.Cache) {
	fmt.Println(cache.InfoForTesting())
}
