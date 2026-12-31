package hermes_test

import (
	"fmt"

	hermes "github.com/realTristan/hermes"
)

func Example() {
	cache := hermes.InitCache()

	// MaxSize: 10, MaxBytes: -1 (no limit), MinWordLength: 3
	if err := cache.FTInit(10, -1, 3); err != nil {
		panic(err)
	}

	err := cache.Set("user_id", map[string]any{
		"name": cache.WithFT("Tristan Simpson"),
		"age":  17,
	})
	if err != nil {
		panic(err)
	}

	results, err := cache.Search(hermes.SearchParams{Query: "tristan", Limit: 100})
	fmt.Println(results, err)
	// Output: [map[age:17 name:Tristan Simpson]] <nil>
}

func ExampleCache_Set() {
	cache := hermes.InitCache()

	// A key can only be set once. Delete it first to change the value
	fmt.Println(cache.Set("user_id", map[string]any{"name": "tristan"}))
	fmt.Println(cache.Set("user_id", map[string]any{"name": "tris"}))
	cache.Delete("user_id")
	fmt.Println(cache.Set("user_id", map[string]any{"name": "tris"}))
	fmt.Println(cache.Get("user_id"))
	// Output:
	// <nil>
	// full-text cache key already exists (user_id). delete it before setting it another value
	// <nil>
	// map[name:tris]
}

func ExampleCache_SearchValues() {
	cache := hermes.InitCache()

	if err := cache.Set("user_id", map[string]any{"name": "tristan", "city": "Waterloo"}); err != nil {
		panic(err)
	}

	// Only search in the fields from the schema
	results, err := cache.SearchValues(hermes.SearchParams{
		Query:  "water",
		Limit:  100,
		Schema: map[string]bool{"city": true},
	})
	fmt.Println(results, err)
	// Output: [map[city:Waterloo name:tristan]] <nil>
}
