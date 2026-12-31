package ftindex

import (
	"errors"
	"strings"

	utils "github.com/realTristan/hermes/utils"
)

// Errors from invalid search parameters.
var (
	ErrInvalidKey   error = errors.New("invalid key")
	ErrInvalidQuery error = errors.New("invalid query")
	ErrInvalidLimit error = errors.New("invalid limit")
)

// SearchParams is a struct that contains the parameters for a search. It has the
// same fields as the one in the packages that use the index.
type SearchParams struct {
	Query  string
	Limit  int
	Strict bool
	Schema map[string]bool
	Key    string
}

// NormalizeWords is a method of the SearchParams struct that prepares the parameters for a
// search in the index, by lowercasing the query and removing any extra whitespace.
//
// Returns:
//   - error: An error if the query or limit is invalid.
func (sp *SearchParams) NormalizeWords() error {
	sp.Query = utils.NormalizeQuery(sp.Query)

	return sp.validate()
}

// NormalizeValue is a method of the SearchParams struct that prepares the parameters for a
// search in the values, by lowercasing the query.
//
// Returns:
//   - error: An error if the query or limit is invalid.
func (sp *SearchParams) NormalizeValue() error {
	sp.Query = strings.ToLower(sp.Query)

	return sp.validate()
}

// NormalizeKey is a method of the SearchParams struct that prepares the parameters for a
// search in the values of a single key.
//
// Returns:
//   - error: An error if the key, query or limit is invalid.
func (sp *SearchParams) NormalizeKey() error {
	if len(sp.Key) == 0 {
		return ErrInvalidKey
	}

	return sp.NormalizeValue()
}

// validate checks the query and the limit.
func (sp *SearchParams) validate() error {
	if len(sp.Query) == 0 {
		return ErrInvalidQuery
	}

	if sp.Limit < 1 {
		return ErrInvalidLimit
	}

	return nil
}
