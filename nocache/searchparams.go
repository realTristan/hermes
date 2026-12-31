package nocache

import "errors"

// SearchParams is a struct that contains the search parameters for the Cache search methods.
type SearchParams struct {
	// The search query
	Query string
	// The limit of search results to return
	Limit int
	// A boolean to indicate whether the search should be strict or not
	Strict bool
	// A map containing the schema to search for
	Schema map[string]bool
	// Key to search in
	Key string
}

// Errors from invalid search parameters.
var (
	errInvalidKey   error = errors.New("invalid key")
	errInvalidQuery error = errors.New("invalid query")
	errInvalidLimit error = errors.New("invalid limit")
)

// validateSearch is a function that checks the query and the limit of a search.
//
// Parameters:
//   - query (string): The search query.
//   - limit (int): The limit of search results to return.
//
// Returns:
//   - error: An error if the query or limit is invalid.
func validateSearch(query string, limit int) error {
	if len(query) == 0 {
		return errInvalidQuery
	}

	if limit < 1 {
		return errInvalidLimit
	}

	return nil
}
