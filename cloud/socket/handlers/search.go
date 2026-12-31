package handlers

import (
	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/cloud/internal/shared"
	utils "github.com/realTristan/hermes/cloud/socket/utils"
)

// Search is a handler function that returns a fiber context handler function for searching the cache for a query.
// Parameters:
//   - p (*utils.Params): A pointer to a utils.Params struct.
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - []byte: A JSON-encoded byte slice containing the search results or an error message if the search fails.
func Search(p *utils.Params, c *hermes.Cache) []byte {
	params, err := getWordSearchParams(p, shared.ErrQueryNotProvided)
	if err != nil {
		return shared.Error(err)
	}

	return shared.JSON(c.Search(params))
}

// SearchOneWord is a handler function that returns a fiber context handler function for searching the cache for a single word query.
// Parameters:
//   - p (*utils.Params): A pointer to a utils.Params struct.
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - []byte: A JSON-encoded byte slice containing the search results or an error message if the search fails.
func SearchOneWord(p *utils.Params, c *hermes.Cache) []byte {
	params, err := getWordSearchParams(p, shared.ErrInvalidQuery)
	if err != nil {
		return shared.Error(err)
	}

	return shared.JSON(c.SearchOneWord(params))
}

// SearchValues is a handler function that returns a fiber context handler function for searching the cache for a query in values.
// Parameters:
//   - p (*utils.Params): A pointer to a utils.Params struct.
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - []byte: A JSON-encoded byte slice containing the search results or an error message if the search fails.
func SearchValues(p *utils.Params, c *hermes.Cache) []byte {
	params, err := getValuesSearchParams(p)
	if err != nil {
		return shared.Error(err)
	}

	return shared.JSON(c.SearchValues(params))
}

// SearchWithKey is a handler function that returns a fiber context handler function for searching the cache for a query with a specific key.
// Parameters:
//   - p (*utils.Params): A pointer to a utils.Params struct.
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - []byte: A JSON-encoded byte slice containing the search results or an error message if the search fails.
func SearchWithKey(p *utils.Params, c *hermes.Cache) []byte {
	params, err := getKeySearchParams(p)
	if err != nil {
		return shared.Error(err)
	}

	return shared.JSON(c.SearchWithKey(params))
}

// getWordSearchParams gets the query, limit, and strict parameters from a request. The provided
// error is returned if there is no query.
func getWordSearchParams(p *utils.Params, queryErr error) (hermes.SearchParams, error) {
	var params hermes.SearchParams

	query, err := utils.GetQueryParam(p)
	if err != nil {
		return params, queryErr
	}

	params.Query = query

	if err := utils.GetLimitParam(p, &params.Limit); err != nil {
		return params, err
	}

	if err := utils.GetStrictParam(p, &params.Strict); err != nil {
		return params, err
	}

	return params, nil
}

// getValuesSearchParams gets the query, limit, and schema parameters from a request.
func getValuesSearchParams(p *utils.Params) (hermes.SearchParams, error) {
	var params hermes.SearchParams

	query, err := utils.GetQueryParam(p)
	if err != nil {
		return params, shared.ErrInvalidQuery
	}

	params.Query = query

	if err := utils.GetLimitParam(p, &params.Limit); err != nil {
		return params, err
	}

	if err := utils.GetSchemaParam(p, &params.Schema); err != nil {
		return params, err
	}

	return params, nil
}

// getKeySearchParams gets the query, key, and limit parameters from a request.
func getKeySearchParams(p *utils.Params) (hermes.SearchParams, error) {
	var params hermes.SearchParams

	query, err := utils.GetQueryParam(p)
	if err != nil {
		return params, shared.ErrInvalidQuery
	}

	params.Query = query

	key, err := utils.GetKeyParam(p)
	if err != nil {
		return params, shared.ErrInvalidKey
	}

	params.Key = key

	if err := utils.GetLimitParam(p, &params.Limit); err != nil {
		return params, err
	}

	return params, nil
}
