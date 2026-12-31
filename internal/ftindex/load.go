package ftindex

import (
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
)

// decodeOptions makes the decoder accept the same files as the encoding/json package.
var decodeOptions jsonv2.Options = json.DefaultOptionsV1()

// LoadObject is a function that reads the entries from a JSON file with an object. The
// file is read one entry at a time, so that it never has to be in memory as a whole.
// Parameters:
//   - file (string): The path to the file.
//
// Returns:
//   - map[string]map[string]any: The entries.
//   - error: An error if the file can't be read, or if it isn't an object with objects.
func LoadObject(file string) (map[string]map[string]any, error) {
	var entries map[string]map[string]any = map[string]map[string]any{}

	err := load(file, jsontext.KindBeginObject, func(decoder *jsontext.Decoder) error {
		token, err := decoder.ReadToken()
		if err != nil {
			return err
		}

		// The token can't be used anymore after reading the entry
		var key string = token.String()

		entries[key], err = decodeEntry(decoder)

		return err
	})

	return entries, err
}

// LoadArray is a function that reads the entries from a JSON file with an array. The
// file is read one entry at a time, so that it never has to be in memory as a whole.
// Parameters:
//   - file (string): The path to the file.
//
// Returns:
//   - []map[string]any: The entries.
//   - error: An error if the file can't be read, or if it isn't an array with objects.
func LoadArray(file string) ([]map[string]any, error) {
	var entries []map[string]any = []map[string]any{}

	err := load(file, jsontext.KindBeginArray, func(decoder *jsontext.Decoder) error {
		entry, err := decodeEntry(decoder)
		entries = append(entries, entry)

		return err
	})

	return entries, err
}

// load opens a file, and calls a function for each of the elements in it.
func load(file string, start jsontext.Kind, readElement func(decoder *jsontext.Decoder) error) error {
	reader, err := os.Open(file) //nolint:gosec // the caller chooses the file
	if err != nil {
		return err
	}
	defer reader.Close() //nolint:errcheck // nothing was written

	if err := readElements(jsontext.NewDecoder(reader, decodeOptions), start, readElement); err != nil {
		return fmt.Errorf("reading %s: %w", file, err)
	}

	return nil
}

// readElements calls a function for each of the elements in an object or array.
func readElements(decoder *jsontext.Decoder, start jsontext.Kind, readElement func(decoder *jsontext.Decoder) error) error {
	token, err := decoder.ReadToken()
	if err != nil {
		return unexpectedEOF(err)
	}

	// A file with null doesn't have any elements
	if token.Kind() == jsontext.KindNull {
		return expectEnd(decoder)
	}

	if token.Kind() != start {
		return fmt.Errorf("the file has to start with %s", start)
	}

	for !isAtEnd(decoder) {
		if err := readElement(decoder); err != nil {
			return unexpectedEOF(err)
		}
	}

	// Read the end of the object or array
	if _, err := decoder.ReadToken(); err != nil {
		return unexpectedEOF(err)
	}

	return expectEnd(decoder)
}

// isAtEnd checks if there are no elements left in the object or array.
func isAtEnd(decoder *jsontext.Decoder) bool {
	var kind jsontext.Kind = decoder.PeekKind()

	return kind == jsontext.KindEndObject || kind == jsontext.KindEndArray
}

// expectEnd returns an error if there is anything left in the file.
func expectEnd(decoder *jsontext.Decoder) error {
	_, err := decoder.ReadToken()
	if errors.Is(err, io.EOF) {
		return nil
	}

	if err != nil {
		return err
	}

	return errors.New("there is more than one value in the file")
}

// unexpectedEOF replaces the error for the end of the file, since it's not supposed to end yet.
func unexpectedEOF(err error) error {
	if errors.Is(err, io.EOF) {
		return io.ErrUnexpectedEOF
	}

	return err
}

// decodeEntry reads a single entry. The full-text maps are replaced by their text.
func decodeEntry(decoder *jsontext.Decoder) (map[string]any, error) {
	var entry map[string]any
	if err := jsonv2.UnmarshalDecode(decoder, &entry, decodeOptions); err != nil {
		return nil, err
	}

	for field, value := range entry {
		if text, ok := Value(value); ok {
			entry[field] = fullText(text)
		}
	}

	return entry, nil
}
