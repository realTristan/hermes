package utils

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/realTristan/hermes/cloud/internal/shared"
)

// GetValueParam is a function that retrieves a value from a query parameter in a Fiber context and decodes it into a value of type T.
// Parameters:
//   - ctx (*fiber.Ctx): A pointer to a Fiber context.
//   - value (*T): A pointer to a value of type T to store the decoded value.
//
// Returns:
//   - error: An error message if the decoding fails or the query parameter is invalid, or nil if the decoding is successful.
func GetValueParam[T any](ctx *fiber.Ctx, value *T) error {
	return getEncodedParam(ctx, shared.ValueParam, &value)
}

// GetMaxSizeParam is a function that retrieves the "maxsize" query parameter from a Fiber context and stores it in an integer pointer.
// Parameters:
//   - ctx (*fiber.Ctx): A pointer to a Fiber context.
//   - maxSize (*int): A pointer to an integer to store the "maxsize" query parameter.
//
// Returns:
//   - error: An error message if the "maxsize" query parameter is invalid or cannot be converted to an integer, or nil if the retrieval is successful.
func GetMaxSizeParam(ctx *fiber.Ctx, maxSize *int) error {
	return getIntParam(ctx, shared.MaxSizeParam, maxSize)
}

// GetMaxBytesParam is a function that retrieves the "maxbytes" query parameter from a Fiber context and stores it in an integer pointer.
// Parameters:
//   - ctx (*fiber.Ctx): A pointer to a Fiber context.
//   - maxBytes (*int): A pointer to an integer to store the "maxbytes" query parameter.
//
// Returns:
//   - error: An error message if the "maxbytes" query parameter is invalid or cannot be converted to an integer, or nil if the retrieval is successful.
func GetMaxBytesParam(ctx *fiber.Ctx, maxBytes *int) error {
	return getIntParam(ctx, shared.MaxBytesParam, maxBytes)
}

// GetMinWordLengthParam is a function that retrieves the "minwordlength" query parameter from a Fiber context and stores it in an integer pointer.
// Parameters:
//   - ctx (*fiber.Ctx): A pointer to a Fiber context.
//   - minWordLength (*int): A pointer to an integer to store the "minwordlength" query parameter.
//
// Returns:
//   - error: An error message if the "minwordlength" query parameter is invalid or cannot be converted to an integer, or nil if the retrieval is successful.
func GetMinWordLengthParam(ctx *fiber.Ctx, minWordLength *int) error {
	return getIntParam(ctx, shared.MinWordLengthParam, minWordLength)
}

// GetJSONParam is a function that retrieves a JSON-encoded value from a query parameter in a Fiber context and decodes it into a value of type T.
// Parameters:
//   - ctx (*fiber.Ctx): A pointer to a Fiber context.
//   - json (*T): A pointer to a value of type T to store the decoded JSON.
//
// Returns:
//   - error: An error message if the decoding fails or the query parameter is invalid, or nil if the decoding is successful.
func GetJSONParam[T any](ctx *fiber.Ctx, json *T) error {
	return getEncodedParam(ctx, shared.JSONParam, &json)
}

// GetSchemaParam is a function that retrieves a schema from a query parameter in a Fiber context and decodes it into a map of string keys and boolean values.
// Parameters:
//   - ctx (*fiber.Ctx): A pointer to a Fiber context.
//   - schema (*map[string]bool): A pointer to a map of string keys and boolean values to store the decoded schema.
//
// Returns:
//   - error: An error message if the decoding fails or the query parameter is invalid, or nil if the decoding is successful.
func GetSchemaParam(ctx *fiber.Ctx, schema *map[string]bool) error {
	return getEncodedParam(ctx, shared.SchemaParam, schema)
}

// GetLimitParam is a function that retrieves the "limit" query parameter from a Fiber context and stores it in an integer pointer.
// Parameters:
//   - ctx (*fiber.Ctx): A pointer to a Fiber context.
//   - limit (*int): A pointer to an integer to store the "limit" query parameter.
//
// Returns:
//   - error: An error message if the "limit" query parameter is invalid or cannot be converted to an integer, or nil if the retrieval is successful.
func GetLimitParam(ctx *fiber.Ctx, limit *int) error {
	return getIntParam(ctx, shared.LimitParam, limit)
}

// GetStrictParam is a function that retrieves the "strict" query parameter from a Fiber context and stores it in a boolean pointer.
// Parameters:
//   - ctx (*fiber.Ctx): A pointer to a Fiber context.
//   - strict (*bool): A pointer to a boolean to store the "strict" query parameter.
//
// Returns:
//   - error: An error message if the "strict" query parameter is invalid or cannot be converted to a boolean, or nil if the retrieval is successful.
func GetStrictParam(ctx *fiber.Ctx, strict *bool) error {
	s, err := getStringParam(ctx, shared.StrictParam)
	if err != nil {
		return err
	}

	b, err := strconv.ParseBool(s)
	if err != nil {
		return err
	}

	*strict = b

	return nil
}

// getStringParam returns a query parameter, or an error if it's missing.
func getStringParam(ctx *fiber.Ctx, name string) (string, error) {
	var value string = ctx.Query(name)
	if len(value) == 0 {
		return "", shared.InvalidParam(name)
	}

	return value, nil
}

// getIntParam stores a query parameter in an integer pointer.
func getIntParam(ctx *fiber.Ctx, name string, value *int) error {
	s, err := getStringParam(ctx, name)
	if err != nil {
		return err
	}

	i, err := strconv.Atoi(s)
	if err != nil {
		return err
	}

	*value = i

	return nil
}

// getEncodedParam decodes a query parameter that is base64-encoded JSON.
func getEncodedParam[T any](ctx *fiber.Ctx, name string, value *T) error {
	s, err := getStringParam(ctx, name)
	if err != nil {
		return err
	}

	return Decode(s, value)
}
