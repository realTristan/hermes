package handlers

import (
	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/cloud/internal/operations"
)

// Search is a function that creates a handler. The handler returns the entries that contain the query.
func Search(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.Search)
}

// SearchOneWord is a function that creates a handler. The handler returns the entries that contain a query with a single word.
func SearchOneWord(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.SearchOneWord)
}

// SearchValues is a function that creates a handler. The handler returns the entries with a value that contains the query, in one of the fields from the schema.
func SearchValues(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.SearchValues)
}

// SearchWithKey is a function that creates a handler. The handler returns the entries where the value of a key contains the query.
func SearchWithKey(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.SearchWithKey)
}
