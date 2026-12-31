package utils

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/realTristan/hermes/cloud/internal/operations"
)

// Query is a struct that gets the parameters from the URL of a request.
type Query struct {
	ctx *fiber.Ctx
}

// NewQuery is a function that creates a Query for a request.
// Parameters:
//   - ctx (*fiber.Ctx): The fiber context of the request.
//
// Returns:
//   - *Query: The parameters. They can only be used until the request is finished.
func NewQuery(ctx *fiber.Ctx) *Query {
	return &Query{ctx: ctx}
}

// String is a method of the Query struct that returns a parameter.
// Parameters:
//   - name (string): The name of the parameter.
//
// Returns:
//   - string: The value, or an empty string if it's missing.
func (q *Query) String(name string) string {
	// Fiber uses the same memory for the next request, so the string could change if it isn't copied
	return strings.Clone(q.ctx.Query(name))
}

// Int is a method of the Query struct that returns a parameter with a number.
// Parameters:
//   - name (string): The name of the parameter.
//
// Returns:
//   - int: The number.
//   - error: An error if the parameter is missing or isn't a number.
func (q *Query) Int(name string) (int, error) {
	return parseParam(q, name, strconv.Atoi)
}

// Bool is a method of the Query struct that returns a parameter that is either true or false.
// Parameters:
//   - name (string): The name of the parameter.
//
// Returns:
//   - bool: The value.
//   - error: An error if the parameter is missing or isn't a boolean.
func (q *Query) Bool(name string) (bool, error) {
	return parseParam(q, name, strconv.ParseBool)
}

// parseParam parses a parameter, or returns the same error as the websocket if it's missing or invalid.
func parseParam[T any](q *Query, name string, parse func(string) (T, error)) (T, error) {
	var value string = q.String(name)
	if len(value) == 0 {
		return *new(T), operations.InvalidParam(name)
	}

	result, err := parse(value)
	if err != nil {
		return *new(T), operations.InvalidParam(name)
	}

	return result, nil
}
