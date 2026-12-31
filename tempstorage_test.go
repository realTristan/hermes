package hermes

import (
	"fmt"
	"strings"
	"testing"

	utils "github.com/realTristan/hermes/utils"
)

// TestMaxWordOverhead makes sure that a word never adds more to the size of the storage than
// what checkMaxBytes expects. If it did, the byte-size limit could be exceeded.
func TestMaxWordOverhead(t *testing.T) {
	var (
		ft   = newFullText(-1, -1, 1)
		ts   = NewTempStorage(ft)
		size = func() int {
			s, err := utils.Size(ts.data)
			if err != nil {
				t.Fatal(err)
			}

			return s
		}
		last = size()
	)
	for key := 0; key < 300; key++ {
		ts.index += key * 1000 // use more bytes for the indices
		for _, word := range []string{"a", fmt.Sprintf("word%d", key/3), strings.Repeat("x", key+1)} {
			if err := ts.insert(ft, fmt.Sprint(key), word); err != nil {
				t.Fatal(err)
			}

			if s := size(); s-last > len(word)+maxWordOverhead {
				t.Fatalf("%q added %d bytes", word, s-last)
			} else {
				last = s
			}
		}
	}
}
