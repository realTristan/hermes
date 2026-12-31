package handlers

import (
	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/cloud/internal/operations"
	utils "github.com/realTristan/hermes/cloud/socket/utils"
)

// FTInit initializes the full-text index.
func FTInit(p *utils.Params, c *hermes.Cache) []byte {
	return operations.FTInit(p, c)
}

// FTInitJson adds the entries from the parameters to the cache, and initializes the full-text index.
func FTInitJson(p *utils.Params, c *hermes.Cache) []byte {
	return operations.FTInitJson(p, c)
}

// FTClean removes everything from the full-text index.
func FTClean(p *utils.Params, c *hermes.Cache) []byte {
	return operations.FTClean(p, c)
}

// FTIsInitialized returns whether the full-text index is initialized.
func FTIsInitialized(p *utils.Params, c *hermes.Cache) []byte {
	return operations.FTIsInitialized(p, c)
}

// FTSetMaxBytes changes the maximum size of the full-text index, in bytes.
func FTSetMaxBytes(p *utils.Params, c *hermes.Cache) []byte {
	return operations.FTSetMaxBytes(p, c)
}

// FTSetMaxSize changes the maximum number of words in the full-text index.
func FTSetMaxSize(p *utils.Params, c *hermes.Cache) []byte {
	return operations.FTSetMaxSize(p, c)
}

// FTSetMinWordLength changes the minimum length of the words in the full-text index.
func FTSetMinWordLength(p *utils.Params, c *hermes.Cache) []byte {
	return operations.FTSetMinWordLength(p, c)
}

// FTStorage returns the words in the full-text index.
func FTStorage(p *utils.Params, c *hermes.Cache) []byte {
	return operations.FTStorage(p, c)
}

// FTStorageSize returns the size of the full-text index, in bytes.
func FTStorageSize(p *utils.Params, c *hermes.Cache) []byte {
	return operations.FTStorageSize(p, c)
}

// FTStorageLength returns the number of words in the full-text index.
func FTStorageLength(p *utils.Params, c *hermes.Cache) []byte {
	return operations.FTStorageLength(p, c)
}

// FTSequenceIndices numbers the indices of the full-text index again.
func FTSequenceIndices(p *utils.Params, c *hermes.Cache) []byte {
	return operations.FTSequenceIndices(p, c)
}
