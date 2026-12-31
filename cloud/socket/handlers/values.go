package handlers

import (
	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/cloud/internal/shared"
	utils "github.com/realTristan/hermes/cloud/socket/utils"
)

// Values is a handler function that returns a fiber context handler function for retrieving all values from the cache.
// Parameters:
//   - _ (*utils.Params): A pointer to a utils.Params struct (unused).
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - []byte: A JSON-encoded byte slice containing all values from the cache or an error message if the retrieval fails.
func Values(_ *utils.Params, c *hermes.Cache) []byte {
	return shared.JSON(c.Values(), nil)
}
