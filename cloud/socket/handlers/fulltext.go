package handlers

import (
	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/cloud/internal/shared"
	utils "github.com/realTristan/hermes/cloud/socket/utils"
)

// FTIsInitialized is a handler function that returns a fiber context handler function for checking if the full-text storage is initialized.
// Parameters:
//   - _ (*utils.Params): A pointer to a utils.Params struct (unused).
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - []byte: A JSON-encoded byte slice containing a boolean value indicating whether the full-text storage is initialized.
func FTIsInitialized(_ *utils.Params, c *hermes.Cache) []byte {
	return shared.Success(c.FTIsInitialized())
}

// FTSetMaxBytes is a handler function that returns a fiber context handler function for setting the maximum number of bytes for the full-text storage.
// Parameters:
//   - p (*utils.Params): A pointer to a utils.Params struct.
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - []byte: A JSON-encoded byte slice containing a success message or an error message if the value is invalid or the setting fails.
func FTSetMaxBytes(p *utils.Params, c *hermes.Cache) []byte {
	var maxBytes int
	if err := utils.GetMaxBytesParam(p, &maxBytes); err != nil {
		return shared.Error(err)
	}

	return shared.Done(c.FTSetMaxBytes(maxBytes))
}

// FTSetMaxSize is a handler function that returns a fiber context handler function for setting the maximum length for the full-text storage.
// Parameters:
//   - p (*utils.Params): A pointer to a utils.Params struct.
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - []byte: A JSON-encoded byte slice containing a success message or an error message if the value is invalid or the setting fails.
func FTSetMaxSize(p *utils.Params, c *hermes.Cache) []byte {
	var maxSize int
	if err := utils.GetMaxSizeParam(p, &maxSize); err != nil {
		return shared.Error(err)
	}

	return shared.Done(c.FTSetMaxSize(maxSize))
}

// FTStorage is a handler function that returns a fiber context handler function for retrieving the full-text storage.
// Parameters:
//   - _ (*utils.Params): A pointer to a utils.Params struct (unused).
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - []byte: A JSON-encoded byte slice containing the full-text storage or an error message if the retrieval fails.
func FTStorage(_ *utils.Params, c *hermes.Cache) []byte {
	return shared.JSON(c.FTStorage())
}

// FTStorageLength is a handler function that returns a fiber context handler function for retrieving the length of the full-text storage.
// Parameters:
//   - _ (*utils.Params): A pointer to a utils.Params struct (unused).
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - []byte: A JSON-encoded byte slice containing the length of the full-text storage or an error message if the retrieval fails.
func FTStorageLength(_ *utils.Params, c *hermes.Cache) []byte {
	return shared.Result(c.FTStorageLength())
}

// FTStorageSize is a handler function that returns a fiber context handler function for retrieving the size of the full-text storage.
// Parameters:
//   - _ (*utils.Params): A pointer to a utils.Params struct (unused).
//   - c (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - []byte: A JSON-encoded byte slice containing the size of the full-text storage or an error message if the retrieval fails.
func FTStorageSize(_ *utils.Params, c *hermes.Cache) []byte {
	return shared.Result(c.FTStorageSize())
}
