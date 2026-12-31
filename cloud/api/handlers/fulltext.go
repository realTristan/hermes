package handlers

import (
	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	utils "github.com/realTristan/hermes/cloud/api/utils"
	"github.com/realTristan/hermes/cloud/internal/shared"
)

// FTIsInitialized is a handler function that returns a fiber context handler function for checking if the full-text search is initialized.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that checks if the full-text search is initialized and returns a success message with a boolean value indicating whether it is initialized.
func FTIsInitialized(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		return ctx.Send(shared.Success(c.FTIsInitialized()))
	}
}

// FTSetMaxBytes is a handler function that returns a fiber context handler function for setting the maximum number of bytes for full-text search.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that sets the maximum number of bytes for full-text search and returns a success message or an error message if the value is not provided or if the setting fails.
func FTSetMaxBytes(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		var maxBytes int
		if err := utils.GetMaxBytesParam(ctx, &maxBytes); err != nil {
			return ctx.Send(shared.Error(err))
		}

		return ctx.Send(shared.Done(c.FTSetMaxBytes(maxBytes)))
	}
}

// FTSetMaxSize is a handler function that returns a fiber context handler function for setting the maximum length for full-text search.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that sets the maximum length for full-text search and returns a success message or an error message if the value is not provided or if the setting fails.
func FTSetMaxSize(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		var maxSize int
		if err := utils.GetMaxSizeParam(ctx, &maxSize); err != nil {
			return ctx.Send(shared.Error(err))
		}

		return ctx.Send(shared.Done(c.FTSetMaxSize(maxSize)))
	}
}

// FTStorage is a handler function that returns a fiber context handler function for getting the full-text storage.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that gets the full-text storage and returns a JSON-encoded string of the data or an error message if the retrieval or encoding fails.
func FTStorage(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		return ctx.Send(shared.JSON(c.FTStorage()))
	}
}

// FTStorageLength is a handler function that returns a fiber context handler function for getting the length of the full-text storage.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that gets the length of the full-text storage and returns a success message with the length or an error message if the retrieval fails.
func FTStorageLength(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		return ctx.Send(shared.Result(c.FTStorageLength()))
	}
}

// FTStorageSize is a handler function that returns a fiber context handler function for getting the size of the full-text storage.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that gets the size of the full-text storage and returns a success message with the size or an error message if the retrieval fails.
func FTStorageSize(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		return ctx.Send(shared.Result(c.FTStorageSize()))
	}
}

// FTSetMinWordLength is a handler function that returns a fiber context handler function for setting the minimum word length for full-text search.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that sets the minimum word length for full-text search and returns a success message or an error message if the value is not provided or if the setting fails.
func FTSetMinWordLength(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		var minWordLength int
		if err := utils.GetMinWordLengthParam(ctx, &minWordLength); err != nil {
			return ctx.Send(shared.Error(err))
		}

		return ctx.Send(shared.Done(c.FTSetMinWordLength(minWordLength)))
	}
}
