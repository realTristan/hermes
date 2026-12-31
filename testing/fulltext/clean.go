package main

import (
	"fmt"

	hermes "github.com/realTristan/hermes"
)

// Test FTClean()
func clean() {
	var (
		cache *hermes.Cache       = hermes.InitCache()
		query hermes.SearchParams = newSearchParams("tristan")
	)

	// Set data
	cache.Set("user_id1", newUser("tristan"))
	cache.Set("user_id1", newUser("tristan"))
	cache.Set("user_id2", newUser("tristan"))

	// Initialize the FT cache
	cache.FTInit(maxSize, maxBytes, minWordLength)

	// Search for a word in the cache
	fmt.Println(cache.SearchOneWord(query))

	// Clean
	cache.FTClean()

	// Search for a word in the cache
	fmt.Println(cache.SearchOneWord(query))
}
