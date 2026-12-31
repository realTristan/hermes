package utils

import (
	"github.com/realTristan/hermes/cloud/internal/operations"
)

// Error is a function that returns an error message with the provided error.
// Parameters:
//   - err (T): The error to include in the error message.
//
// Returns:
//   - []byte: A byte slice containing the error message with the provided error.
func Error[T any](err T) []byte {
	return operations.Error(err)
}
