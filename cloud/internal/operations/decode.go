package operations

import (
	"encoding/base64"
	"encoding/json"
)

// Decode is a function that decodes a base64-encoded string and unmarshals the resulting JSON into a provided value.
// Parameters:
//   - s (string): The base64-encoded string to decode and unmarshal.
//   - v (*T): A pointer to a value of type T to unmarshal the JSON into.
//
// Returns:
//   - error: An error if the decoding or unmarshaling fails, or nil if successful.
func Decode[T any](s string, v *T) error {
	data, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, v)
}
