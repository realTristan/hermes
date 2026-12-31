package nocache

import "github.com/realTristan/hermes/internal/ftindex"

// WFTGetValueFromMap gets the full-text value from a map. It returns an empty
// string if the value is not a map, or doesn't contain the correct keys.
func WFTGetValueFromMap(value any) string {
	text, _ := ftindex.Value(value)

	return text
}

// WithFT creates a full-text value, which is a map that can be used in the data for InitWithMapSlice.
// Values that aren't created with this are stored without being added to the index.
func WithFT(value string) map[string]any {
	return ftindex.NewValue(value)
}
