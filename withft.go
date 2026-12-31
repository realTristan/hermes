package hermes

// WFT is a struct that represents a value to be set in the cache and in the full-text cache.
type WFT struct {
	value string
}

// WithFT is a function that creates a new WFT struct with the specified value.
//
// Parameters:
//   - value: A string representing the value to set in the cache and in the full-text cache.
//
// Returns:
//   - A WFT struct with the specified value or the initial string
func (c *Cache) WithFT(value string) *WFT {
	return &WFT{value}
}

// Set changes the value of the WFT struct. It doesn't affect values that are already in the cache.
func (wft *WFT) Set(value string) {
	wft.value = value
}

// Value returns the value of the WFT struct.
func (wft *WFT) Value() string {
	return wft.value
}

// WFTGetValue is a function that gets the full-text value from a WFT struct, or from a map.
//
// Parameters:
//   - value: any representing the value to get the full-text value from.
//
// Returns:
//   - A string representing the full-text value, or an empty string if the value is neither.
func WFTGetValue(value any) string {
	v, _ := wftGetValue(value)
	return v
}

// WFTGetValueFromMap is a function that gets the full-text value from a map.
//
// Parameters:
//   - value: any representing the value to get the full-text value from.
//
// Returns:
//   - A string representing the full-text value, or an empty string if the value is not a map or does not contain the correct keys.
func WFTGetValueFromMap(value any) string {
	v, _ := wftGetValueFromMap(value)
	return v
}

// wftGetValue is the same as WFTGetValue, but it also returns whether the value is a
// full-text value, since that can be an empty string.
func wftGetValue(value any) (string, bool) {
	if wft, ok := value.(*WFT); ok && wft != nil {
		return wft.value, true
	}
	return wftGetValueFromMap(value)
}

// wftGetValueFromMap is the same as WFTGetValueFromMap, but it also returns whether the
// value is a full-text value.
func wftGetValueFromMap(value any) (string, bool) {
	v, ok := value.(map[string]any)
	if !ok || len(v) != 2 {
		return "", false
	}

	// Verify that the map has the correct keys
	if ft, ok := v["$hermes.full_text"].(bool); !ok || !ft {
		return "", false
	}
	ftv, ok := v["$hermes.value"].(string)
	return ftv, ok
}
