package main

import (
	"fmt"
	"strings"
	"time"

	gzip "github.com/realTristan/hermes/compression/gzip"
	"github.com/realTristan/hermes/compression/zlib"
	utils "github.com/realTristan/hermes/utils"
)

const (
	testWord    string = "computer"
	repetitions int    = 100
)

type (
	compressFunc   func(v []byte) ([]byte, error)
	decompressFunc func(v []byte) (string, error)
)

func main() {
	var value string = strings.Repeat(testWord, repetitions)

	testCompression("gzip", value, gzip.Compress, gzip.Decompress)
	testCompression("zlib", value, zlib.Compress, zlib.Decompress)
}

// Compress and decompress a value, and print the durations and sizes
func testCompression(name string, value string, compress compressFunc, decompress decompressFunc) {
	fmt.Println(name)

	// Compress the value
	var start time.Time = time.Now()

	compressed, err := compress([]byte(value))
	if err != nil {
		panic(err)
	}

	fmt.Println(time.Since(start))

	// Decompress the value
	start = time.Now()

	decompressed, err := decompress(compressed)
	if err != nil {
		panic(err)
	}

	fmt.Println(time.Since(start))

	// Print the sizes
	fmt.Println(utils.Size(decompressed))
	fmt.Println(utils.Size(compressed))
}
