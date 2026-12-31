package handlers

import (
	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/cloud/internal/operations"
	utils "github.com/realTristan/hermes/cloud/socket/utils"
)

// Search returns the entries that contain the query.
func Search(p *utils.Params, c *hermes.Cache) []byte {
	return operations.Search(p, c)
}

// SearchOneWord returns the entries that contain a query with a single word.
func SearchOneWord(p *utils.Params, c *hermes.Cache) []byte {
	return operations.SearchOneWord(p, c)
}

// SearchValues returns the entries with a value that contains the query, in one of the fields from the schema.
func SearchValues(p *utils.Params, c *hermes.Cache) []byte {
	return operations.SearchValues(p, c)
}

// SearchWithKey returns the entries where the value of a key contains the query.
func SearchWithKey(p *utils.Params, c *hermes.Cache) []byte {
	return operations.SearchWithKey(p, c)
}
