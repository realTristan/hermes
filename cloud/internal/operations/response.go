// Package operations contains everything that the HTTP and websocket servers can do with a cache. Each
// operation gets its parameters from a request, and returns the response.
package operations

import (
	"encoding/json"
	"fmt"
)

// The formats of the responses. The values have to be JSON-encoded.
const (
	errorFormat   string = `{"success":false,"error":%s}`
	successFormat string = `{"success":true,"data":%s}`
)

// null is the data of a success message that doesn't have any.
const null string = "null"

// Error is a function that returns an error message with the provided error.
// Parameters:
//   - err (T): The error to include in the error message.
//
// Returns:
//   - []byte: A byte slice containing the error message with the provided error.
func Error[T any](err T) []byte {
	// Encode the message, because it can contain quotes. Encoding a string never fails.
	message, _ := json.Marshal(fmt.Sprint(err))

	return fmt.Appendf(nil, errorFormat, message)
}

// Success is a function that returns a success message with the provided data.
// Parameters:
//   - v (T): The data to include in the success message. Strings are expected to already be JSON-encoded.
//
// Returns:
//   - []byte: A byte slice containing the success message with the provided data.
func Success[T any](v T) []byte {
	if s, ok := any(v).(string); ok {
		return fmt.Appendf(nil, successFormat, s)
	}

	data, err := json.Marshal(v)
	if err != nil {
		return Error(err)
	}

	return fmt.Appendf(nil, successFormat, data)
}

// Done is a function that returns the response of an operation that doesn't have a result.
// Parameters:
//   - err (error): The error from the operation, or nil if it was successful.
//
// Returns:
//   - []byte: A success message, or an error message if there was an error.
func Done(err error) []byte {
	if err != nil {
		return Error(err)
	}

	return Success(null)
}

// Result is a function that returns the response of an operation that has a result.
// Parameters:
//   - v (T): The result.
//   - err (error): The error from the operation, or nil if it was successful.
//
// Returns:
//   - []byte: A success message with the result, or an error message if there was an error.
func Result[T any](v T, err error) []byte {
	if err != nil {
		return Error(err)
	}

	return Success(v)
}

// JSON is a function that returns the response of an operation where the result is the entire response.
// Parameters:
//   - v (T): The result.
//   - err (error): The error from the operation, or nil if it was successful.
//
// Returns:
//   - []byte: The JSON-encoded result, or an error message if there was an error.
func JSON[T any](v T, err error) []byte {
	if err != nil {
		return Error(err)
	}

	data, err := json.Marshal(v)
	if err != nil {
		return Error(err)
	}

	return data
}
