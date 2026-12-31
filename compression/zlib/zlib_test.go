package zlib_test

import (
	"strings"
	"testing"

	"github.com/realTristan/hermes/compression/zlib"
)

func TestCompress(t *testing.T) {
	for _, value := range []string{"", "a", "caf\u00e9 \x00\xff", strings.Repeat("computer", 1000)} {
		compressed, err := zlib.Compress([]byte(value))
		if err != nil {
			t.Fatal(err)
		}

		got, err := zlib.Decompress(compressed)
		if err != nil || got != value {
			t.Errorf("Decompress(Compress(%.20q)) = %.20q, %v", value, got, err)
		}
	}
}

func TestDecompressInvalid(t *testing.T) {
	compressed, err := zlib.Compress([]byte("computer"))
	if err != nil {
		t.Fatal(err)
	}

	for name, value := range map[string][]byte{
		"empty":         nil,
		"not zlib":      []byte("computer"),
		"missing bytes": compressed[:len(compressed)-1],
	} {
		if _, err := zlib.Decompress(value); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
