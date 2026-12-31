package handlers

import (
	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/cloud/internal/shared"
)

// Get is a handler function that returns a fiber context handler function for getting a value from the cache.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that gets a value from the cache using a key provided in the query string and returns a JSON-encoded string of the value or an error message if the key is not provided or if the retrieval or encoding fails.
func Get(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		var key string = ctx.Query(shared.KeyParam)
		if len(key) == 0 {
			return ctx.Send(shared.Error(shared.ErrKeyNotProvided))
		}

		return ctx.Send(shared.JSON(c.Get(key), nil))
	}
}

// GetAll is a handler function that returns a fiber context handler function for getting all the data from the cache.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that gets all the data from the cache and returns a success message with a JSON-encoded string of the data or an error message if the retrieval or encoding fails.
func GetAll(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		return ctx.Send(shared.JSON(shared.Entries(c), nil))
	}
}
