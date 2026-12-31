// Package handlers contains the functions that respond to the HTTP requests. They write the result of an
// operation to the response, which is the same as the response from the websocket.
package handlers

import (
	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/cloud/internal/operations"
)

// Set is a function that creates a handler. The handler stores a value in the cache.
func Set(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.Set)
}

// Get is a function that creates a handler. The handler returns the value of a key.
func Get(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.Get)
}

// Delete is a function that creates a handler. The handler removes a key from the cache.
func Delete(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.Delete)
}

// Exists is a function that creates a handler. The handler returns whether a key is in the cache.
func Exists(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.Exists)
}

// GetAll is a function that creates a handler. The handler returns all of the keys with their values.
func GetAll(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.GetAll)
}

// Keys is a function that creates a handler. The handler returns all of the keys.
func Keys(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.Keys)
}

// Values is a function that creates a handler. The handler returns all of the values.
func Values(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.Values)
}

// Length is a function that creates a handler. The handler returns the number of keys.
func Length(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.Length)
}

// Clean is a function that creates a handler. The handler removes everything from the cache.
func Clean(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.Clean)
}

// Info is a function that creates a handler. The handler returns the statistics of the cache.
func Info(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.Info)
}

// InfoForTesting is a function that creates a handler. The handler returns the statistics of the cache, and everything that's in it.
func InfoForTesting(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.InfoForTesting)
}
