// Package handlers contains the functions that can be called using the websocket.
package handlers

import (
	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/cloud/internal/operations"
	utils "github.com/realTristan/hermes/cloud/socket/utils"
)

// Set stores a value in the cache.
func Set(p *utils.Params, c *hermes.Cache) []byte {
	return operations.Set(p, c)
}

// Get returns the value of a key.
func Get(p *utils.Params, c *hermes.Cache) []byte {
	return operations.Get(p, c)
}

// Delete removes a key from the cache.
func Delete(p *utils.Params, c *hermes.Cache) []byte {
	return operations.Delete(p, c)
}

// Exists returns whether a key is in the cache.
func Exists(p *utils.Params, c *hermes.Cache) []byte {
	return operations.Exists(p, c)
}

// GetAll returns all of the keys with their values.
func GetAll(p *utils.Params, c *hermes.Cache) []byte {
	return operations.GetAll(p, c)
}

// Keys returns all of the keys.
func Keys(p *utils.Params, c *hermes.Cache) []byte {
	return operations.Keys(p, c)
}

// Values returns all of the values.
func Values(p *utils.Params, c *hermes.Cache) []byte {
	return operations.Values(p, c)
}

// Length returns the number of keys.
func Length(p *utils.Params, c *hermes.Cache) []byte {
	return operations.Length(p, c)
}

// Clean removes everything from the cache.
func Clean(p *utils.Params, c *hermes.Cache) []byte {
	return operations.Clean(p, c)
}

// Info returns the statistics of the cache.
func Info(p *utils.Params, c *hermes.Cache) []byte {
	return operations.Info(p, c)
}

// InfoForTesting returns the statistics of the cache, and everything that's in it.
func InfoForTesting(p *utils.Params, c *hermes.Cache) []byte {
	return operations.InfoForTesting(p, c)
}
