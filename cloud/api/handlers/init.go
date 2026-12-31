package handlers

import (
	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	utils "github.com/realTristan/hermes/cloud/api/utils"
	"github.com/realTristan/hermes/cloud/internal/shared"
)

// FTInit is a handler function that returns a fiber context handler function for initializing the full-text search cache.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that initializes the full-text search cache using the max length, max bytes, and min word length parameters provided in the query string and returns a success message or an error message if the parameters are not provided or if the initialization fails.
func FTInit(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		settings, err := getFTSettings(ctx)
		if err != nil {
			return ctx.Send(shared.Error(err))
		}

		err = c.FTInit(settings.maxSize, settings.maxBytes, settings.minWordLength)

		return ctx.Send(shared.Done(err))
	}
}

// FTInitJson is a handler function that returns a fiber context handler function for initializing the full-text search cache with a JSON object.
// Parameters:
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - func(ctx *fiber.Ctx) error: A fiber context handler function that initializes the full-text search cache using a JSON object, max length, max bytes, and min word length parameters provided in the query string and returns a success message or an error message if the parameters are not provided or if the initialization fails.
func FTInitJson(c *hermes.Cache) func(ctx *fiber.Ctx) error {
	return func(ctx *fiber.Ctx) error {
		settings, err := getFTSettings(ctx)
		if err != nil {
			return ctx.Send(shared.Error(err))
		}

		var data map[string]map[string]any
		if err := utils.GetJSONParam(ctx, &data); err != nil {
			return ctx.Send(shared.Error(err))
		}

		err = c.FTInitWithMap(data, settings.maxSize, settings.maxBytes, settings.minWordLength)

		return ctx.Send(shared.Done(err))
	}
}

// ftSettings is a struct that contains the settings to initialize the full-text cache with.
type ftSettings struct {
	maxSize       int
	maxBytes      int
	minWordLength int
}

// getFTSettings gets the full-text settings from the request parameters.
func getFTSettings(ctx *fiber.Ctx) (ftSettings, error) {
	var settings ftSettings

	if err := utils.GetMaxSizeParam(ctx, &settings.maxSize); err != nil {
		return settings, err
	}

	if err := utils.GetMaxBytesParam(ctx, &settings.maxBytes); err != nil {
		return settings, err
	}

	if err := utils.GetMinWordLengthParam(ctx, &settings.minWordLength); err != nil {
		return settings, err
	}

	return settings, nil
}
