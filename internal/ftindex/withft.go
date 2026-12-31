package ftindex

import "slices"

// The keys that a map must have for its value to be added to the full-text index.
const (
	fullTextKey string = "$hermes.full_text"
	valueKey    string = "$hermes.value"
)

// fullTextMapLength is the number of keys in a full-text map.
const fullTextMapLength int = 2

// fullText is a value from a full-text map. The files that are loaded use this while
// they're waiting to be indexed, because it's a lot smaller than a map.
type fullText string

// NewValue is a function that creates a full-text map.
// Parameters:
//   - text (string): The text.
//
// Returns:
//   - map[string]any: The map.
func NewValue(text string) map[string]any {
	return map[string]any{
		fullTextKey: true,
		valueKey:    text,
	}
}

// Value is a function that gets the text from a full-text value.
// Parameters:
//   - value (any): The value to get the text from.
//
// Returns:
//   - string: The text.
//   - bool: false if it isn't a full-text value.
func Value(value any) (string, bool) {
	switch v := value.(type) {
	case fullText:
		return string(v), true
	case map[string]any:
		return valueFromMap(v)
	}

	return "", false
}

// valueFromMap returns the text from a map, or false if it doesn't have the correct keys.
func valueFromMap(value map[string]any) (string, bool) {
	if len(value) != fullTextMapLength {
		return "", false
	}

	if isFullText, ok := value[fullTextKey].(bool); !ok || !isFullText {
		return "", false
	}

	text, ok := value[valueKey].(string)

	return text, ok
}

// TakeFields is a function that replaces the full-text values in an entry by plain strings.
// Parameters:
//   - entry (map[string]any): The entry.
//   - getText (func(value any) (string, bool)): Returns the text from a value, or false if it isn't a full-text value.
//
// Returns:
//   - []string: The names of the fields that were replaced. They're sorted, so that indexing
//     them in this order gives the same result every time.
func TakeFields(entry map[string]any, getText func(value any) (string, bool)) []string {
	var fields []string

	for field, value := range entry {
		if text, ok := getText(value); ok {
			entry[field] = text
			fields = append(fields, field)
		}
	}

	slices.Sort(fields)

	return fields
}
