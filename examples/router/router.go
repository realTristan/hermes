// /////////////////////////////////////////////////////////////////////////////
//
// Run Command: go run .
//
// Host URL: http://localhost:8000/courses?q=computer&limit=100&strict=false
//
// /////////////////////////////////////////////////////////////////////////////
package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"

	hermes "github.com/realTristan/hermes"
)

// The settings for the server and the search
const (
	address       string = "localhost:8000"
	dataPath      string = "../../testing/data/data_hash.json"
	minWordLength int    = 3
)

// The values that are used if a query parameter isn't provided
const (
	defaultQuery  string = "CS"
	defaultLimit  int    = 100
	defaultStrict bool   = false
)

// Global full text variable
var cache *hermes.Cache

// Main function
func main() {
	cache = hermes.InitCache()
	if err := cache.FTInitWithJson(dataPath, -1, -1, minWordLength); err != nil {
		log.Fatal(err)
	}

	// Print host
	fmt.Printf(" >> Listening on: http://%s/\n", address)

	// Listen and serve
	http.HandleFunc("/courses", Handler)
	log.Fatal(http.ListenAndServe(address, nil))
}

// Handle the incoming http request
func Handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")

	var (
		params hermes.SearchParams = getSearchParams(r.URL.Query())
		start  time.Time           = time.Now()
	)

	// Search for a word in the cache
	res, err := cache.Search(params)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)

		return
	}

	// Print the duration
	fmt.Printf("Found %v results in %v\n", len(res), time.Since(start))

	// Write the courses to the json response
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Println(err)
	}
}

// Get the search parameters from the url
func getSearchParams(values url.Values) hermes.SearchParams {
	return hermes.SearchParams{
		Query:  cmp.Or(values.Get("q"), defaultQuery),
		Limit:  getLimit(values.Get("limit")),
		Strict: getStrict(values.Get("strict")),
	}
}

// Get the limit, or the default one if it's not provided
func getLimit(value string) int {
	if len(value) == 0 {
		return defaultLimit
	}

	var limit, _ = strconv.Atoi(value)

	return limit
}

// Get whether the search is strict, or the default if it's not provided
func getStrict(value string) bool {
	if len(value) == 0 {
		return defaultStrict
	}

	var strict, _ = strconv.ParseBool(value)

	return strict
}
