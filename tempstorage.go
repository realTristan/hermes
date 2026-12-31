package hermes

// TempStorage used to hold the full-text data while values were being inserted.
//
// Deprecated: The values are inserted into the FullText struct directly now, so this doesn't do anything.
type TempStorage struct{}

// NewTempStorage is a function that creates a new TempStorage object.
//
// Deprecated: This doesn't do anything anymore.
func NewTempStorage(_ *FullText) *TempStorage {
	return &TempStorage{}
}
