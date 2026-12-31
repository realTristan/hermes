package utils

import (
	"github.com/gofiber/fiber/v2"
	"github.com/realTristan/hermes/cloud/internal/operations"
)

// GetValueParam is a function that retrieves a value from a query parameter in a Fiber context and decodes it into a value of type T.
// Parameters:
//   - ctx (*fiber.Ctx): A pointer to a Fiber context.
//   - value (*T): A pointer to a value of type T to store the decoded value.
//
// Returns:
//   - error: An error message if the decoding fails or the query parameter is invalid, or nil if the decoding is successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the String method of the Query struct, and Decode the result.
func GetValueParam[T any](ctx *fiber.Ctx, value *T) error {
	return operations.Encoded(NewQuery(ctx), operations.ValueParam, &value)
}

// GetMaxSizeParam is a function that retrieves the "maxsize" query parameter from a Fiber context and stores it in an integer pointer.
// Parameters:
//   - ctx (*fiber.Ctx): A pointer to a Fiber context.
//   - maxSize (*int): A pointer to an integer to store the "maxsize" query parameter.
//
// Returns:
//   - error: An error message if the "maxsize" query parameter is invalid or cannot be converted to an integer, or nil if the retrieval is successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the Int method of the Query struct.
func GetMaxSizeParam(ctx *fiber.Ctx, maxSize *int) error {
	value, err := NewQuery(ctx).Int(operations.MaxSizeParam)

	return operations.Store(maxSize, value, err)
}

// GetMaxBytesParam is a function that retrieves the "maxbytes" query parameter from a Fiber context and stores it in an integer pointer.
// Parameters:
//   - ctx (*fiber.Ctx): A pointer to a Fiber context.
//   - maxBytes (*int): A pointer to an integer to store the "maxbytes" query parameter.
//
// Returns:
//   - error: An error message if the "maxbytes" query parameter is invalid or cannot be converted to an integer, or nil if the retrieval is successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the Int method of the Query struct.
func GetMaxBytesParam(ctx *fiber.Ctx, maxBytes *int) error {
	value, err := NewQuery(ctx).Int(operations.MaxBytesParam)

	return operations.Store(maxBytes, value, err)
}

// GetMinWordLengthParam is a function that retrieves the "minwordlength" query parameter from a Fiber context and stores it in an integer pointer.
// Parameters:
//   - ctx (*fiber.Ctx): A pointer to a Fiber context.
//   - minWordLength (*int): A pointer to an integer to store the "minwordlength" query parameter.
//
// Returns:
//   - error: An error message if the "minwordlength" query parameter is invalid or cannot be converted to an integer, or nil if the retrieval is successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the Int method of the Query struct.
func GetMinWordLengthParam(ctx *fiber.Ctx, minWordLength *int) error {
	value, err := NewQuery(ctx).Int(operations.MinWordLengthParam)

	return operations.Store(minWordLength, value, err)
}

// GetJSONParam is a function that retrieves a JSON-encoded value from a query parameter in a Fiber context and decodes it into a value of type T.
// Parameters:
//   - ctx (*fiber.Ctx): A pointer to a Fiber context.
//   - json (*T): A pointer to a value of type T to store the decoded JSON.
//
// Returns:
//   - error: An error message if the decoding fails or the query parameter is invalid, or nil if the decoding is successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the String method of the Query struct, and Decode the result.
func GetJSONParam[T any](ctx *fiber.Ctx, json *T) error {
	return operations.Encoded(NewQuery(ctx), operations.JSONParam, &json)
}

// GetSchemaParam is a function that retrieves a schema from a query parameter in a Fiber context and decodes it into a map of string keys and boolean values.
// Parameters:
//   - ctx (*fiber.Ctx): A pointer to a Fiber context.
//   - schema (*map[string]bool): A pointer to a map of string keys and boolean values to store the decoded schema.
//
// Returns:
//   - error: An error message if the decoding fails or the query parameter is invalid, or nil if the decoding is successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the String method of the Query struct, and Decode the result.
func GetSchemaParam(ctx *fiber.Ctx, schema *map[string]bool) error {
	return operations.Encoded(NewQuery(ctx), operations.SchemaParam, schema)
}

// GetLimitParam is a function that retrieves the "limit" query parameter from a Fiber context and stores it in an integer pointer.
// Parameters:
//   - ctx (*fiber.Ctx): A pointer to a Fiber context.
//   - limit (*int): A pointer to an integer to store the "limit" query parameter.
//
// Returns:
//   - error: An error message if the "limit" query parameter is invalid or cannot be converted to an integer, or nil if the retrieval is successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the Int method of the Query struct.
func GetLimitParam(ctx *fiber.Ctx, limit *int) error {
	value, err := NewQuery(ctx).Int(operations.LimitParam)

	return operations.Store(limit, value, err)
}

// GetStrictParam is a function that retrieves the "strict" query parameter from a Fiber context and stores it in a boolean pointer.
// Parameters:
//   - ctx (*fiber.Ctx): A pointer to a Fiber context.
//   - strict (*bool): A pointer to a boolean to store the "strict" query parameter.
//
// Returns:
//   - error: An error message if the "strict" query parameter is invalid or cannot be converted to a boolean, or nil if the retrieval is successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the Bool method of the Query struct.
func GetStrictParam(ctx *fiber.Ctx, strict *bool) error {
	value, err := NewQuery(ctx).Bool(operations.StrictParam)

	return operations.Store(strict, value, err)
}
