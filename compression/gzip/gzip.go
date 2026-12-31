// Package gzip compresses and decompresses values.
package gzip

import (
	"bytes"
	"compress/gzip"
	"io"
)

// Compress is a function that compresses a value using gzip compression.
//
// Parameters:
//   - v: A byte slice representing the value to compress.
//
// Returns:
//   - A byte slice representing the compressed value.
//   - An error if there was an error compressing the value.
//
// Example usage:
//
//	compressed, err := Compress([]byte("value")) // compressed == []byte{...}, err == nil
func Compress(v []byte) ([]byte, error) {
	var (
		b      *bytes.Buffer = new(bytes.Buffer)
		writer *gzip.Writer  = gzip.NewWriter(b)
	)

	if _, err := writer.Write(v); err != nil {
		return nil, err
	}

	if err := writer.Close(); err != nil {
		return nil, err
	}

	return b.Bytes(), nil
}

// Decompress is a function that decompresses a byte slice using gzip decompression.
//
// Parameters:
//   - v: A byte slice representing the compressed value to decompress.
//
// Returns:
//   - A string representing the decompressed value.
//   - An error if there was an error decompressing the value.
//
// Example usage:
//
//	decompressed, err := Decompress([]byte{...}) // decompressed == "value", err == nil
func Decompress(v []byte) (string, error) {
	var b *bytes.Buffer = bytes.NewBuffer(v)

	reader, err := gzip.NewReader(b)
	if err != nil {
		return "", err
	}

	data, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}

	return string(data), nil
}
