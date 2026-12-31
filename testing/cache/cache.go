package main

import (
	"fmt"

	Hermes "github.com/realTristan/hermes"
)

// The settings for the FT cache
const (
	maxSize       int = 3
	maxBytes      int = -1
	minWordLength int = -1
)

// The age of the test users
const userAge int = 17

// The keys that are used by the test
var keys []string = []string{"user_id1", "user_id2", "user_id3"}

// Test Set, Get, Delete, Clean, Length, Values, Keys, and Exists
func main() {
	var cache *Hermes.Cache = Hermes.InitCache()
	cache.FTInit(maxSize, maxBytes, minWordLength)

	// Set data. The second time returns an error, because the keys already exist
	setData(cache)
	setData(cache)

	printEntries(cache)
	printContents(cache)

	// Delete data
	cache.Delete(keys[0])
	printEntries(cache)

	// Clean data
	cache.Clean()
	printEntries(cache)
	printContents(cache)
}

// Set the same data for all of the keys
func setData(cache *Hermes.Cache) {
	var data = map[string]any{
		"name": cache.WithFT("Tristan"),
		"age":  userAge,
	}

	for _, key := range keys {
		if err := cache.Set(key, data); err != nil {
			fmt.Println(err)
		}
	}
}

// Print the data for all of the keys, and whether they exist
func printEntries(cache *Hermes.Cache) {
	for _, key := range keys {
		fmt.Println(key, cache.Exists(key), cache.Get(key))
	}
}

// Print the length, values, and keys
func printContents(cache *Hermes.Cache) {
	fmt.Println(cache.Length())
	fmt.Println(cache.Values())
	fmt.Println(cache.Keys())
}
