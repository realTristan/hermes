package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	utils "github.com/realTristan/hermes/cloud/api/utils"
	"github.com/realTristan/hermes/cloud/internal/shared"
)

// Set is a handler function that returns a fiber context handler function for setting a value in the cache.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that sets a value in the cache using the key and value parameters provided in the query string and returns a success message or an error message if the set fails or if the parameters are not provided.
func Set(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		var key string = ctx.Query(shared.KeyParam)
		if len(key) == 0 {
			return ctx.Send(shared.Error(shared.ErrInvalidKey))
		}

		var value map[string]any
		if err := utils.GetValueParam(ctx, &value); err != nil {
			return ctx.Send(shared.Error(err))
		}

		// The key has to be copied, because fiber reuses the request's memory
		key = strings.Clone(key)

		return ctx.Send(shared.Done(c.Set(key, value)))
	}
}
