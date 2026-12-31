package main

import (
	"fmt"

	hermes "github.com/realTristan/hermes"
)

// Test Delete()
func delete() {
	var (
		cache *hermes.Cache  = initFTCache()
		data  map[string]any = newUser("tristan")
	)

	// print cache info
	printInfo(cache)

	// Set data
	cache.Set("user_id1", data)
	cache.Set("user_id1", data)
	cache.Set("user_id2", data)

	// print cache info
	printInfo(cache)

	// Delete data
	cache.Delete("user_id1")
	cache.Delete("user_id1")

	// Get data
	fmt.Println(cache.Get("user_id1"))
	fmt.Println(cache.Get("user_id2"))

	// Exists
	fmt.Println(cache.Exists("user_id1"))
	fmt.Println(cache.Exists("user_id2"))

	// Length
	fmt.Println(cache.Length())

	// Values
	fmt.Println(cache.Values())

	// Keys
	fmt.Println(cache.Keys())

	// Print the cache info
	printInfo(cache)
}
