package nocache

// WFTGetValueFromMap gets the full-text value from a map. It returns an empty
// string if the value is not a map, or doesn't contain the correct keys.
func WFTGetValueFromMap(value any) string {
	v, _ := wftGetValueFromMap(value)
	return v
}

// wftGetValueFromMap is the same as WFTGetValueFromMap, but it also returns whether the
// value is a full-text value, since that can be an empty string.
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
