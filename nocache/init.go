package nocache

import (
	"sync"

	utils "github.com/realTristan/hermes/utils"
)

// Initialize the full-text cache with the provided data.
// This function is thread safe.
func InitWithMapSlice(data []map[string]any, minWordLength int) (*FullText, error) {
	var ft *FullText = &FullText{
		mutex:         &sync.RWMutex{},
		storage:       make(map[string]any),
		words:         []string{},
		minWordLength: minWordLength,
	}

	// Load the data
	ft.insert(data)

	// Return the full-text cache
	return ft, nil
}

// Initialize the full-text cache with the provided json file.
// This function is thread safe.
func InitWithJson(file string, minWordLength int) (*FullText, error) {
	// Read the json data
	if data, err := utils.ReadJson[[]map[string]any](file); err != nil {
		return nil, err
	} else {
		return InitWithMapSlice(data, minWordLength)
	}
}
