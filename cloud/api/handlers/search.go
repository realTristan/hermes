package handlers

import (
	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	utils "github.com/realTristan/hermes/cloud/api/utils"
	"github.com/realTristan/hermes/cloud/internal/shared"
)

// Search is a handler function that returns a fiber context handler function for searching the cache.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that searches the cache using the query, limit, strict, and schema parameters provided in the query string and returns a JSON-encoded string of the search results or an error message if the search fails or if the parameters are not provided.
func Search(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		params, err := getWordSearchParams(ctx, shared.ErrQueryNotProvided)
		if err != nil {
			return ctx.Send(shared.Error(err))
		}

		return ctx.Send(shared.JSON(c.Search(params)))
	}
}

// SearchOneWord is a handler function that returns a fiber context handler function for searching the cache for a single word.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that searches the cache for a single word using the query, limit, and strict parameters provided in the query string and returns a JSON-encoded string of the search results or an error message if the search fails or if the parameters are not provided.
func SearchOneWord(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		params, err := getWordSearchParams(ctx, shared.ErrInvalidQuery)
		if err != nil {
			return ctx.Send(shared.Error(err))
		}

		return ctx.Send(shared.JSON(c.SearchOneWord(params)))
	}
}

// SearchValues is a handler function that returns a fiber context handler function for searching the cache for values.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that searches the cache for values using the query, limit, and schema parameters provided in the query string and returns a JSON-encoded string of the search results or an error message if the search fails or if the parameters are not provided.
func SearchValues(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		params, err := getValuesSearchParams(ctx)
		if err != nil {
			return ctx.Send(shared.Error(err))
		}

		return ctx.Send(shared.JSON(c.SearchValues(params)))
	}
}

// SearchWithKey is a handler function that returns a fiber context handler function for searching the cache with a specific key.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that searches the cache with a specific key using the query and limit parameters provided in the query string and returns a JSON-encoded string of the search results or an error message if the search fails or if the parameters are not provided.
func SearchWithKey(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		params, err := getKeySearchParams(ctx)
		if err != nil {
			return ctx.Send(shared.Error(err))
		}

		return ctx.Send(shared.JSON(c.SearchWithKey(params)))
	}
}

// getWordSearchParams gets the query, limit, and strict parameters from a request. The provided
// error is returned if there is no query.
func getWordSearchParams(ctx *fiber.Ctx, queryErr error) (hermes.SearchParams, error) {
	var params hermes.SearchParams

	params.Query = ctx.Query(shared.QueryParam)
	if len(params.Query) == 0 {
		return params, queryErr
	}

	if err := utils.GetLimitParam(ctx, &params.Limit); err != nil {
		return params, err
	}

	if err := utils.GetStrictParam(ctx, &params.Strict); err != nil {
		return params, err
	}

	return params, nil
}

// getValuesSearchParams gets the query, limit, and schema parameters from a request.
func getValuesSearchParams(ctx *fiber.Ctx) (hermes.SearchParams, error) {
	var params hermes.SearchParams

	params.Query = ctx.Query(shared.QueryParam)
	if len(params.Query) == 0 {
		return params, shared.ErrInvalidQuery
	}

	if err := utils.GetLimitParam(ctx, &params.Limit); err != nil {
		return params, err
	}

	if err := utils.GetSchemaParam(ctx, &params.Schema); err != nil {
		return params, err
	}

	return params, nil
}

// getKeySearchParams gets the query, key, and limit parameters from a request.
func getKeySearchParams(ctx *fiber.Ctx) (hermes.SearchParams, error) {
	var params hermes.SearchParams

	params.Query = ctx.Query(shared.QueryParam)
	if len(params.Query) == 0 {
		return params, shared.ErrInvalidQuery
	}

	params.Key = ctx.Query(shared.KeyParam)
	if len(params.Key) == 0 {
		return params, shared.ErrInvalidKey
	}

	if err := utils.GetLimitParam(ctx, &params.Limit); err != nil {
		return params, err
	}

	return params, nil
}
