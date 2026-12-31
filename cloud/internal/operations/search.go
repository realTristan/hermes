package operations

import (
	hermes "github.com/realTristan/hermes"
)

// Search returns the entries that contain the query.
func Search(p Params, c *hermes.Cache) []byte {
	return search(p, c.Search, errQueryNotProvided, addLimit, addStrict)
}

// SearchOneWord returns the entries that contain a query with a single word.
func SearchOneWord(p Params, c *hermes.Cache) []byte {
	return search(p, c.SearchOneWord, errInvalidQuery, addLimit, addStrict)
}

// SearchValues returns the entries with a value that contains the query, in one of the fields from the schema.
func SearchValues(p Params, c *hermes.Cache) []byte {
	return search(p, c.SearchValues, errInvalidQuery, addLimit, addSchema)
}

// SearchWithKey returns the entries where the value of a key contains the query.
func SearchWithKey(p Params, c *hermes.Cache) []byte {
	return search(p, c.SearchWithKey, errInvalidQuery, addKey, addLimit)
}

// addParam gets a parameter from a request, and adds it to the ones for a search.
type addParam func(p Params, sp *hermes.SearchParams) error

// search calls a search function with the query, and the other parameters that it needs. The
// provided error is returned if there is no query.
func search(
	p Params,
	find func(hermes.SearchParams) ([]map[string]any, error),
	queryErr error,
	addParams ...addParam,
) []byte {
	sp := hermes.SearchParams{Query: p.String(QueryParam)}
	if len(sp.Query) == 0 {
		return Error(queryErr)
	}

	for _, add := range addParams {
		if err := add(p, &sp); err != nil {
			return Error(err)
		}
	}

	return JSON(find(sp))
}

// addKey adds the key to the parameters for a search.
func addKey(p Params, sp *hermes.SearchParams) error {
	sp.Key = p.String(KeyParam)
	if len(sp.Key) == 0 {
		return errInvalidKey
	}

	return nil
}

// addLimit adds the limit to the parameters for a search.
func addLimit(p Params, sp *hermes.SearchParams) error {
	limit, err := p.Int(LimitParam)
	sp.Limit = limit

	return err
}

// addStrict adds whether the search is strict to the parameters for a search.
func addStrict(p Params, sp *hermes.SearchParams) error {
	strict, err := p.Bool(StrictParam)
	sp.Strict = strict

	return err
}

// addSchema adds the schema to the parameters for a search.
func addSchema(p Params, sp *hermes.SearchParams) error {
	return Encoded(p, SchemaParam, &sp.Schema)
}
