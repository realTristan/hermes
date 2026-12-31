package handlers

import (
	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	utils "github.com/realTristan/hermes/cloud/api/utils"
	"github.com/realTristan/hermes/cloud/internal/operations"
)

// newHandler creates a handler that responds with the result of an operation.
func newHandler(c *hermes.Cache, operation func(p operations.Params, c *hermes.Cache) []byte) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		ctx.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSONCharsetUTF8)

		return ctx.Send(operation(utils.NewQuery(ctx), c))
	}
}
