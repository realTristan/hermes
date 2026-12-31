package utils

import (
	"encoding/json"
	"fmt"
)

// Error is a function that returns an error message with the provided error.
// Parameters:
//   - err (T): The error to include in the error message.
//
// Returns:
//   - []byte: A byte slice containing the error message with the provided error.
func Error[T any](err T) []byte {
	// Encode the message, because it can contain quotes. Encoding a string never fails.
	message, _ := json.Marshal(fmt.Sprint(err))
	return []byte(fmt.Sprintf(`{"success":false,"error":%s}`, message))
}

// Success is a function that returns a success message with the provided data.
// Parameters:
//   - v (T): The data to include in the success message. Strings are expected to already be JSON-encoded.
//
// Returns:
//   - []byte: A byte slice containing the success message with the provided data.
func Success[T any](v T) []byte {
	if s, ok := any(v).(string); ok {
		return []byte(fmt.Sprintf(`{"success":true,"data":%s}`, s))
	}
	data, err := json.Marshal(v)
	if err != nil {
		return Error(err)
	}
	return []byte(fmt.Sprintf(`{"success":true,"data":%s}`, data))
}
