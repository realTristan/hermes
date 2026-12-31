package main

import (
	"fmt"

	hermes "github.com/realTristan/hermes"
)

func insert_key_merge() {
	var cache *hermes.Cache = initFTCache()

	// Set data
	cache.Set("user_id1", newUser(cache.WithFT("tristan")))
	cache.Set("user_id2", newUser(cache.WithFT("tris is cool")))

	// Search for tris
	fmt.Println(cache.Search(newSearchParams("tris is")))

	// print cache info
	printInfo(cache)
}
