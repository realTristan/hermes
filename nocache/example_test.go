package nocache_test

import (
	"fmt"

	hermes "github.com/realTristan/hermes/nocache"
)

func Example() {
	data := []map[string]any{
		{"id": 1, "name": hermes.WithFT("Tristan Simpson")},
	}

	// MinWordLength: 3
	ft, err := hermes.InitWithMapSlice(data, 3)
	if err != nil {
		panic(err)
	}

	results, err := ft.Search(hermes.SearchParams{Query: "tristan", Limit: 100})
	fmt.Println(results, err)
	// Output: [map[id:1 name:Tristan Simpson]] <nil>
}
