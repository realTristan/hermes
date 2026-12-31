package handlers

import (
	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/cloud/internal/shared"
	utils "github.com/realTristan/hermes/cloud/socket/utils"
)

// FTInit is a handler function that returns a fiber context handler function for initializing the full-text search cache.
// Parameters:
//   - p (*utils.Params): A pointer to a utils.Params struct.
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - []byte: A JSON-encoded byte slice containing a success message or an error message if the initialization fails.
func FTInit(p *utils.Params, c *hermes.Cache) []byte {
	settings, err := getFTSettings(p)
	if err != nil {
		return shared.Error(err)
	}

	err = c.FTInit(settings.maxSize, settings.maxBytes, settings.minWordLength)

	return shared.Done(err)
}

// FTInitJson is a handler function that returns a fiber context handler function for initializing the full-text search cache with a JSON object.
// Parameters:
//   - p (*utils.Params): A pointer to a utils.Params struct.
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - []byte: A JSON-encoded byte slice containing a success message or an error message if the initialization fails.
func FTInitJson(p *utils.Params, c *hermes.Cache) []byte {
	settings, err := getFTSettings(p)
	if err != nil {
		return shared.Error(err)
	}

	var data map[string]map[string]any
	if err := utils.GetJSONParam(p, &data); err != nil {
		return shared.Error(err)
	}

	err = c.FTInitWithMap(data, settings.maxSize, settings.maxBytes, settings.minWordLength)

	return shared.Done(err)
}

// ftSettings is a struct that contains the settings to initialize the full-text cache with.
type ftSettings struct {
	maxSize       int
	maxBytes      int
	minWordLength int
}

// getFTSettings gets the full-text settings from the request parameters.
func getFTSettings(p *utils.Params) (ftSettings, error) {
	var settings ftSettings

	if err := utils.GetMaxSizeParam(p, &settings.maxSize); err != nil {
		return settings, err
	}

	if err := utils.GetMaxBytesParam(p, &settings.maxBytes); err != nil {
		return settings, err
	}

	if err := utils.GetMinWordLengthParam(p, &settings.minWordLength); err != nil {
		return settings, err
	}

	return settings, nil
}
