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
