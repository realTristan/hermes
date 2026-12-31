package main

import (
	hermes "github.com/realTristan/hermes/nocache"
	"github.com/realTristan/hermes/testing/bench"
	utils "github.com/realTristan/hermes/utils"
)

const (
	dataPath      string = "../../data/data_array.json"
	searchQuery   string = "computer"
	searchLimit   int    = 100
	minWordLength int    = 3
)

// Results: hermes is about 40x faster than a basic search
func main() {
	basicSearch()
	hermesSearch()
}

// Search without using hermes
func basicSearch() {
	data, err := utils.ReadJson[[]map[string]any](dataPath)
	if err != nil {
		panic(err)
	}

	bench.Measure("Basic", func() {
		bench.BasicSearch(data, searchQuery)
	})
}

// Search using hermes
func hermesSearch() {
	ft, err := hermes.InitWithJson(dataPath, minWordLength)
	if err != nil {
		panic(err)
	}

	var params hermes.SearchParams = hermes.SearchParams{
		Query:  searchQuery,
		Limit:  searchLimit,
		Strict: false,
	}

	bench.Measure("hermes", func() {
		if _, err := ft.Search(params); err != nil {
			panic(err)
		}
	})
}
