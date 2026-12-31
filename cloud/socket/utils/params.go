package utils

import (
	"encoding/json"
	"errors"

	"github.com/realTristan/hermes/cloud/internal/operations"
)

// Params is a struct that represents the query parameters.
// Fields:
//   - values: a map of the query parameters
type Params struct {
	values map[string]any
}

// ParseParams is a function that parses a JSON-encoded byte slice into a Params struct.
// Parameters:
//   - msg ([]byte): A JSON-encoded byte slice containing the parameters to parse.
//
// Returns:
//   - (*Params, error): A pointer to a Params struct and an error if the parsing fails, or nil if successful.
func ParseParams(msg []byte) (*Params, error) {
	var data = new(Params)
	if err := json.Unmarshal(msg, &data.values); err != nil {
		return nil, err
	}

	return data, nil
}

// Get is a method of the Params struct that retrieves the value of a query parameter with the provided key.
// Parameters:
//   - key (string): The key of the query parameter to retrieve.
//
// Returns:
//   - any: The value of the query parameter with the provided key.
func (p *Params) Get(key string) any {
	return p.values[key]
}

// GetFunction is a method of the Params struct that retrieves the value of the "function" query parameter.
// Returns:
//   - (string, error): The value of the "function" query parameter and an error if the parameter is not provided or is not a string, or nil if successful.
func (p *Params) GetFunction() (string, error) {
	function, ok := p.Get(operations.FunctionParam).(string)
	if !ok {
		return "", errors.New("no function provided")
	}

	return function, nil
}

// String is a method of the Params struct that returns a parameter with text.
// Parameters:
//   - name (string): The name of the parameter.
//
// Returns:
//   - string: The value, or an empty string if it's missing or has another type.
func (p *Params) String(name string) string {
	value, _ := p.Get(name).(string)

	return value
}

// Int is a method of the Params struct that returns a parameter with a number.
// Parameters:
//   - name (string): The name of the parameter.
//
// Returns:
//   - int: The number.
//   - error: An error if the parameter is missing, or isn't a whole number that fits in an int.
func (p *Params) Int(name string) (int, error) {
	number, ok := p.Get(name).(float64)
	if !ok || float64(int(number)) != number {
		return 0, operations.InvalidParam(name)
	}

	return int(number), nil
}

// Bool is a method of the Params struct that returns a parameter that is either true or false.
// Parameters:
//   - name (string): The name of the parameter.
//
// Returns:
//   - bool: The value.
//   - error: An error if the parameter is missing or isn't a boolean.
func (p *Params) Bool(name string) (bool, error) {
	value, ok := p.Get(name).(bool)
	if !ok {
		return false, operations.InvalidParam(name)
	}

	return value, nil
}

// GetKeyParam is a function that retrieves the value of the "key" query parameter from a Params struct.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//
// Returns:
//   - (string, error): The value of the "key" query parameter and an error if the parameter is not provided or is not a string, or nil if successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the String method of the Params struct.
func GetKeyParam(p *Params) (string, error) {
	var key string = p.String(operations.KeyParam)
	if len(key) == 0 {
		return "", errors.New("no key provided")
	}

	return key, nil
}

// GetQueryParam is a function that retrieves the value of the "query" query parameter from a Params struct.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//
// Returns:
//   - (string, error): The value of the "query" query parameter and an error if the parameter is not provided or is not a string, or nil if successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the String method of the Params struct.
func GetQueryParam(p *Params) (string, error) {
	var query string = p.String(operations.QueryParam)
	if len(query) == 0 {
		return "", errors.New("no query provided")
	}

	return query, nil
}

// GetValueParam is a generic function that retrieves the value of the "value" query parameter from a Params struct and decodes it into a provided value.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//   - value (*T): A pointer to a value of type T to decode the "value" query parameter into.
//
// Returns:
//   - error: An error if the decoding fails or the "value" query parameter is not provided or is not a string, or nil if successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the String method of the Params struct, and Decode the result.
func GetValueParam[T any](p *Params, value *T) error {
	return operations.Encoded(p, operations.ValueParam, &value)
}

// GetMaxSizeParam is a function that retrieves the value of the "maxsize" query parameter from a Params struct and stores it in a provided integer pointer.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//   - maxSize (*int): A pointer to an integer to store the value of the "maxsize" query parameter.
//
// Returns:
//   - error: An error if the "maxsize" query parameter is not provided or is not a float64, or nil if successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the Int method of the Params struct.
func GetMaxSizeParam(p *Params, maxSize *int) error {
	value, err := p.Int(operations.MaxSizeParam)

	return operations.Store(maxSize, value, err)
}

// GetMaxBytesParam is a function that retrieves the value of the "maxbytes" query parameter from a Params struct and stores it in a provided integer pointer.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//   - maxBytes (*int): A pointer to an integer to store the value of the "maxbytes" query parameter.
//
// Returns:
//   - error: An error if the "maxbytes" query parameter is not provided or is not a float64, or nil if successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the Int method of the Params struct.
func GetMaxBytesParam(p *Params, maxBytes *int) error {
	value, err := p.Int(operations.MaxBytesParam)

	return operations.Store(maxBytes, value, err)
}

// GetMinWordLengthParam is a function that retrieves the value of the "minwordlength" query parameter from a Params struct and stores it in a provided integer pointer.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//   - minWordLength (*int): A pointer to an integer to store the value of the "minwordlength" query parameter.
//
// Returns:
//   - error: An error if the "minwordlength" query parameter is not provided or is not a float64, or nil if successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the Int method of the Params struct.
func GetMinWordLengthParam(p *Params, minWordLength *int) error {
	value, err := p.Int(operations.MinWordLengthParam)

	return operations.Store(minWordLength, value, err)
}

// GetJSONParam is a generic function that retrieves the value of the "json" query parameter from a Params struct and decodes it into a provided value.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//   - json (*T): A pointer to a value of type T to decode the "json" query parameter into.
//
// Returns:
//   - error: An error if the decoding fails or the "json" query parameter is not provided or is not a string, or nil if successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the String method of the Params struct, and Decode the result.
func GetJSONParam[T any](p *Params, json *T) error {
	return operations.Encoded(p, operations.JSONParam, &json)
}

// GetSchemaParam is a function that retrieves the value of the "schema" query parameter from a Params struct and decodes it into a provided map of string-boolean pairs.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//   - schema (*map[string]bool): A pointer to a map of string-boolean pairs to decode the "schema" query parameter into.
//
// Returns:
//   - error: An error if the decoding fails or the "schema" query parameter is not provided or is not a string, or nil if successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the String method of the Params struct, and Decode the result.
func GetSchemaParam(p *Params, schema *map[string]bool) error {
	return operations.Encoded(p, operations.SchemaParam, schema)
}

// GetLimitParam is a function that retrieves the value of the "limit" query parameter from a Params struct and stores it in a provided integer pointer.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//   - limit (*int): A pointer to an integer to store the value of the "limit" query parameter.
//
// Returns:
//   - error: An error if the "limit" query parameter is not provided or is not a float64, or nil if successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the Int method of the Params struct.
func GetLimitParam(p *Params, limit *int) error {
	value, err := p.Int(operations.LimitParam)

	return operations.Store(limit, value, err)
}

// GetStrictParam is a function that retrieves the value of the "strict" query parameter from a Params struct and stores it in a provided boolean pointer.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//   - strict (*bool): A pointer to a boolean to store the value of the "strict" query parameter.
//
// Returns:
//   - error: An error if the "strict" query parameter is not provided or is not a boolean, or nil if successful.
//
// Deprecated: Hermes doesn't use this anymore. Use the Bool method of the Params struct.
func GetStrictParam(p *Params, strict *bool) error {
	value, err := p.Bool(operations.StrictParam)

	return operations.Store(strict, value, err)
}
