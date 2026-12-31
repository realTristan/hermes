package handlers

import (
	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/cloud/internal/shared"
	utils "github.com/realTristan/hermes/cloud/socket/utils"
)

// Set is a handler function that returns a fiber context handler function for setting a value in the cache.
// Parameters:
//   - p (*utils.Params): A pointer to a utils.Params struct.
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - []byte: A JSON-encoded byte slice containing a success message or an error message if the set operation fails.
func Set(p *utils.Params, c *hermes.Cache) []byte {
	key, err := utils.GetKeyParam(p)
	if err != nil {
		return shared.Error(shared.ErrInvalidKey)
	}

	var value map[string]any
	if err := utils.GetValueParam(p, &value); err != nil {
		return shared.Error(err)
	}

	return shared.Done(c.Set(key, value))
}
