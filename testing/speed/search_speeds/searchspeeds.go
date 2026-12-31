package main

import (
	"fmt"
	"maps"
	"slices"

	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/testing/bench"
	utils "github.com/realTristan/hermes/utils"
)

const (
	dataPath      string = "../../data/data_hash.json"
	basicQuery    string = "computer"
	hermesQuery   string = "computer science"
	searchLimit   int    = 100
	minWordLength int    = 3
)

func main() {
	basicSearch()
	hermesSearch()
}

// Search without using hermes
func basicSearch() {
	data, err := utils.ReadJson[map[string]map[string]any](dataPath)
	if err != nil {
		panic(err)
	}

	var items []map[string]any = slices.Collect(maps.Values(data))

	bench.Measure("Basic", func() {
		bench.BasicSearch(items, basicQuery)
	})
}

// Search using hermes
func hermesSearch() {
	var cache *hermes.Cache = hermes.InitCache()

	if err := cache.FTInitWithJson(dataPath, -1, -1, minWordLength); err != nil {
		panic(err)
	}

	var (
		total  int                 = 0
		params hermes.SearchParams = hermes.SearchParams{
			Query:  hermesQuery,
			Limit:  searchLimit,
			Strict: false,
		}
	)

	bench.Measure("hermes", func() {
		results, err := cache.Search(params)
		if err != nil {
			panic(err)
		}

		total += len(results)
	})

	fmt.Println("hermes: Results: ", total)
}
