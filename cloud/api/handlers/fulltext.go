package handlers

import (
	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/cloud/internal/operations"
)

// FTInit is a function that creates a handler. The handler initializes the full-text index.
func FTInit(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.FTInit)
}

// FTInitJson is a function that creates a handler. The handler adds the entries from the parameters to the cache, and initializes the full-text index.
func FTInitJson(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.FTInitJson)
}

// FTClean is a function that creates a handler. The handler removes everything from the full-text index.
func FTClean(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.FTClean)
}

// FTIsInitialized is a function that creates a handler. The handler returns whether the full-text index is initialized.
func FTIsInitialized(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.FTIsInitialized)
}

// FTSetMaxBytes is a function that creates a handler. The handler changes the maximum size of the full-text index, in bytes.
func FTSetMaxBytes(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.FTSetMaxBytes)
}

// FTSetMaxSize is a function that creates a handler. The handler changes the maximum number of words in the full-text index.
func FTSetMaxSize(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.FTSetMaxSize)
}

// FTSetMinWordLength is a function that creates a handler. The handler changes the minimum length of the words in the full-text index.
func FTSetMinWordLength(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.FTSetMinWordLength)
}

// FTStorage is a function that creates a handler. The handler returns the words in the full-text index.
func FTStorage(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.FTStorage)
}

// FTStorageSize is a function that creates a handler. The handler returns the size of the full-text index, in bytes.
func FTStorageSize(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.FTStorageSize)
}

// FTStorageLength is a function that creates a handler. The handler returns the number of words in the full-text index.
func FTStorageLength(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.FTStorageLength)
}

// FTSequenceIndices is a function that creates a handler. The handler numbers the indices of the full-text index again.
func FTSequenceIndices(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return newHandler(c, operations.FTSequenceIndices)
}
