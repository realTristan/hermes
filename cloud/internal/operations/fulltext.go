package operations

import (
	hermes "github.com/realTristan/hermes"
)

// FTInit initializes the full-text index.
func FTInit(p Params, c *hermes.Cache) []byte {
	settings, err := getSettings(p)
	if err != nil {
		return Error(err)
	}

	return Done(c.FTInit(settings.maxSize, settings.maxBytes, settings.minWordLength))
}

// FTInitJson adds the entries from the parameters to the cache, and initializes the full-text index.
func FTInitJson(p Params, c *hermes.Cache) []byte {
	settings, err := getSettings(p)
	if err != nil {
		return Error(err)
	}

	var data map[string]map[string]any
	if err := Encoded(p, JSONParam, &data); err != nil {
		return Error(err)
	}

	return Done(c.FTInitWithMap(data, settings.maxSize, settings.maxBytes, settings.minWordLength))
}

// FTClean removes everything from the full-text index.
func FTClean(_ Params, c *hermes.Cache) []byte {
	return Done(c.FTClean())
}

// FTIsInitialized returns whether the full-text index is initialized.
func FTIsInitialized(_ Params, c *hermes.Cache) []byte {
	return Success(c.FTIsInitialized())
}

// FTSetMaxBytes changes the maximum size of the full-text index, in bytes.
func FTSetMaxBytes(p Params, c *hermes.Cache) []byte {
	return withInt(p, MaxBytesParam, c.FTSetMaxBytes)
}

// FTSetMaxSize changes the maximum number of words in the full-text index.
func FTSetMaxSize(p Params, c *hermes.Cache) []byte {
	return withInt(p, MaxSizeParam, c.FTSetMaxSize)
}

// FTSetMinWordLength changes the minimum length of the words in the full-text index.
func FTSetMinWordLength(p Params, c *hermes.Cache) []byte {
	return withInt(p, MinWordLengthParam, c.FTSetMinWordLength)
}

// FTStorage returns the words in the full-text index.
func FTStorage(_ Params, c *hermes.Cache) []byte {
	return JSON(c.FTStorage())
}

// FTStorageSize returns the size of the full-text index, in bytes.
func FTStorageSize(_ Params, c *hermes.Cache) []byte {
	return Result(c.FTStorageSize())
}

// FTStorageLength returns the number of words in the full-text index.
func FTStorageLength(_ Params, c *hermes.Cache) []byte {
	return Result(c.FTStorageLength())
}

// FTSequenceIndices numbers the indices of the full-text index again.
func FTSequenceIndices(_ Params, c *hermes.Cache) []byte {
	c.FTSequenceIndices()

	return Done(nil)
}

// settings are the settings that a full-text index is initialized with.
type settings struct {
	maxSize       int
	maxBytes      int
	minWordLength int
}

// getSettings gets the full-text settings from the parameters.
func getSettings(p Params) (settings, error) {
	maxSize, err := p.Int(MaxSizeParam)
	if err != nil {
		return settings{}, err
	}

	maxBytes, err := p.Int(MaxBytesParam)
	if err != nil {
		return settings{}, err
	}

	minWordLength, err := p.Int(MinWordLengthParam)

	return settings{maxSize, maxBytes, minWordLength}, err
}

// withInt calls a function with a number from the parameters.
func withInt(p Params, name string, f func(value int) error) []byte {
	value, err := p.Int(name)
	if err != nil {
		return Error(err)
	}

	return Done(f(value))
}
