package ftindex

// The keys that a map must have for its value to be added to the full-text index.
const (
	fullTextKey string = "$hermes.full_text"
	valueKey    string = "$hermes.value"
)

// fullTextMapLength is the number of keys in a full-text map.
const fullTextMapLength int = 2

// ValueFromMap is a function that gets the full-text value from a map.
// Parameters:
//   - value (any): The value to get the full-text value from.
//
// Returns:
//   - string: The full-text value.
//   - bool: false if the value isn't a full-text map.
func ValueFromMap(value any) (string, bool) {
	v, ok := value.(map[string]any)
	if !ok || len(v) != fullTextMapLength {
		return "", false
	}

	if isFullText, ok := v[fullTextKey].(bool); !ok || !isFullText {
		return "", false
	}

	ftv, ok := v[valueKey].(string)

	return ftv, ok
}
