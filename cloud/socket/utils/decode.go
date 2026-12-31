package utils

import (
	"github.com/realTristan/hermes/cloud/internal/operations"
)

// Decode is a generic function that decodes a base64-encoded string and unmarshals the resulting JSON into a provided value.
// Parameters:
//   - s (string): The base64-encoded string to decode and unmarshal.
//   - v (*T): A pointer to a value of type T to unmarshal the JSON into.
//
// Returns:
//   - error: An error if the decoding or unmarshaling fails, or nil if successful.
func Decode[T any](s string, v *T) error {
	return operations.Decode(s, v)
}
