package operations

import (
	hermes "github.com/realTristan/hermes"
)

// Set stores a value in the cache.
func Set(p Params, c *hermes.Cache) []byte {
	key := p.String(KeyParam)
	if len(key) == 0 {
		return Error(errInvalidKey)
	}

	var value map[string]any
	if err := Encoded(p, ValueParam, &value); err != nil {
		return Error(err)
	}

	return Done(c.Set(key, value))
}

// Get returns the value of a key.
func Get(p Params, c *hermes.Cache) []byte {
	return withKey(p, func(key string) []byte {
		return JSON(c.Get(key), nil)
	})
}

// Delete removes a key from the cache.
func Delete(p Params, c *hermes.Cache) []byte {
	return withKey(p, func(key string) []byte {
		c.Delete(key)

		return Done(nil)
	})
}

// Exists returns whether a key is in the cache.
func Exists(p Params, c *hermes.Cache) []byte {
	return withKey(p, func(key string) []byte {
		return Success(c.Exists(key))
	})
}

// GetAll returns all of the keys with their values.
func GetAll(_ Params, c *hermes.Cache) []byte {
	return JSON(c.Entries(), nil)
}

// Keys returns all of the keys.
func Keys(_ Params, c *hermes.Cache) []byte {
	return JSON(c.Keys(), nil)
}

// Values returns all of the values.
func Values(_ Params, c *hermes.Cache) []byte {
	return JSON(c.Values(), nil)
}

// Length returns the number of keys.
func Length(_ Params, c *hermes.Cache) []byte {
	return Success(c.Length())
}

// Clean removes everything from the cache.
func Clean(_ Params, c *hermes.Cache) []byte {
	c.Clean()

	return Done(nil)
}

// Info returns the statistics of the cache.
func Info(_ Params, c *hermes.Cache) []byte {
	return Result(c.Info())
}

// InfoForTesting returns the statistics of the cache, and everything that's in it.
func InfoForTesting(_ Params, c *hermes.Cache) []byte {
	return Result(c.InfoForTesting())
}

// withKey calls a function with the key from the parameters, or returns an error if there is none.
func withKey(p Params, f func(key string) []byte) []byte {
	key := p.String(KeyParam)
	if len(key) == 0 {
		return Error(errKeyNotProvided)
	}

	return f(key)
}
