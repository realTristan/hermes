package nocache

import "github.com/realTristan/hermes/internal/ftindex"

// WFTGetValueFromMap gets the full-text value from a map. It returns an empty
// string if the value is not a map, or doesn't contain the correct keys.
func WFTGetValueFromMap(value any) string {
	v, _ := ftindex.ValueFromMap(value)

	return v
}
