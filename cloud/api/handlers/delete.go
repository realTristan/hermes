package handlers

import (
	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/cloud/internal/shared"
)

// Delete is a handler function that returns a fiber context handler function for deleting a key from the cache.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that deletes a key from the cache and returns a success message or an error message if the key is not provided.
func Delete(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		var key string = ctx.Query(shared.KeyParam)
		if len(key) == 0 {
			return ctx.Send(shared.Error(shared.ErrKeyNotProvided))
		}

		c.Delete(key)

		return ctx.Send(shared.Done(nil))
	}
}
