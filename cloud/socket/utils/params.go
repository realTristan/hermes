package utils

import (
	"encoding/json"
	"errors"

	"github.com/realTristan/hermes/cloud/internal/shared"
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
	function, ok := p.Get(shared.FunctionParam).(string)
	if !ok {
		return "", errors.New("no function provided")
	}

	return function, nil
}

// GetKeyParam is a function that retrieves the value of the "key" query parameter from a Params struct.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//
// Returns:
//   - (string, error): The value of the "key" query parameter and an error if the parameter is not provided or is not a string, or nil if successful.
func GetKeyParam(p *Params) (string, error) {
	key, ok := p.Get(shared.KeyParam).(string)
	if !ok || len(key) == 0 {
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
func GetQueryParam(p *Params) (string, error) {
	query, ok := p.Get(shared.QueryParam).(string)
	if !ok || len(query) == 0 {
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
func GetValueParam[T any](p *Params, value *T) error {
	return getEncodedParam(p, shared.ValueParam, &value)
}

// GetMaxSizeParam is a function that retrieves the value of the "maxsize" query parameter from a Params struct and stores it in a provided integer pointer.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//   - maxSize (*int): A pointer to an integer to store the value of the "maxsize" query parameter.
//
// Returns:
//   - error: An error if the "maxsize" query parameter is not provided or is not a float64, or nil if successful.
func GetMaxSizeParam(p *Params, maxSize *int) error {
	return getIntParam(p, shared.MaxSizeParam, maxSize)
}

// GetMaxBytesParam is a function that retrieves the value of the "maxbytes" query parameter from a Params struct and stores it in a provided integer pointer.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//   - maxBytes (*int): A pointer to an integer to store the value of the "maxbytes" query parameter.
//
// Returns:
//   - error: An error if the "maxbytes" query parameter is not provided or is not a float64, or nil if successful.
func GetMaxBytesParam(p *Params, maxBytes *int) error {
	return getIntParam(p, shared.MaxBytesParam, maxBytes)
}

// GetMinWordLengthParam is a function that retrieves the value of the "minwordlength" query parameter from a Params struct and stores it in a provided integer pointer.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//   - minWordLength (*int): A pointer to an integer to store the value of the "minwordlength" query parameter.
//
// Returns:
//   - error: An error if the "minwordlength" query parameter is not provided or is not a float64, or nil if successful.
func GetMinWordLengthParam(p *Params, minWordLength *int) error {
	return getIntParam(p, shared.MinWordLengthParam, minWordLength)
}

// GetJSONParam is a generic function that retrieves the value of the "json" query parameter from a Params struct and decodes it into a provided value.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//   - json (*T): A pointer to a value of type T to decode the "json" query parameter into.
//
// Returns:
//   - error: An error if the decoding fails or the "json" query parameter is not provided or is not a string, or nil if successful.
func GetJSONParam[T any](p *Params, json *T) error {
	return getEncodedParam(p, shared.JSONParam, &json)
}

// GetSchemaParam is a function that retrieves the value of the "schema" query parameter from a Params struct and decodes it into a provided map of string-boolean pairs.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//   - schema (*map[string]bool): A pointer to a map of string-boolean pairs to decode the "schema" query parameter into.
//
// Returns:
//   - error: An error if the decoding fails or the "schema" query parameter is not provided or is not a string, or nil if successful.
func GetSchemaParam(p *Params, schema *map[string]bool) error {
	return getEncodedParam(p, shared.SchemaParam, schema)
}

// GetLimitParam is a function that retrieves the value of the "limit" query parameter from a Params struct and stores it in a provided integer pointer.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//   - limit (*int): A pointer to an integer to store the value of the "limit" query parameter.
//
// Returns:
//   - error: An error if the "limit" query parameter is not provided or is not a float64, or nil if successful.
func GetLimitParam(p *Params, limit *int) error {
	return getIntParam(p, shared.LimitParam, limit)
}

// GetStrictParam is a function that retrieves the value of the "strict" query parameter from a Params struct and stores it in a provided boolean pointer.
// Parameters:
//   - p (*Params): A pointer to a Params struct.
//   - strict (*bool): A pointer to a boolean to store the value of the "strict" query parameter.
//
// Returns:
//   - error: An error if the "strict" query parameter is not provided or is not a boolean, or nil if successful.
func GetStrictParam(p *Params, strict *bool) error {
	b, ok := p.Get(shared.StrictParam).(bool)
	if !ok {
		return shared.InvalidParam(shared.StrictParam)
	}

	*strict = b

	return nil
}

// getIntParam stores a parameter in an integer pointer. JSON numbers are always decoded as a float64.
func getIntParam(p *Params, name string, value *int) error {
	number, ok := p.Get(name).(float64)
	if !ok {
		return shared.InvalidParam(name)
	}

	*value = int(number)

	return nil
}

// getEncodedParam decodes a parameter that is base64-encoded JSON.
func getEncodedParam[T any](p *Params, name string, value *T) error {
	s, ok := p.Get(name).(string)
	if !ok || len(s) == 0 {
		return shared.InvalidParam(name)
	}

	return Decode(s, value)
}
