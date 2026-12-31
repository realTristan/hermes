package hermes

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

// defaultLimit is the limit of search results if none is provided.
const defaultLimit int = 10

// validate is a method of the SearchParams struct that checks the query and the limit. If no limit is
// provided, it is set to the default one.
//
// Returns:
//   - error: An error if the query or limit is invalid.
func (sp *SearchParams) validate() error {
	if len(sp.Query) == 0 {
		return errInvalidQuery
	}

	if sp.Limit < 0 {
		return errInvalidLimit
	}

	if sp.Limit == 0 {
		sp.Limit = defaultLimit
	}

	return nil
}
