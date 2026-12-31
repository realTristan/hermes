package hermes

import (
	"fmt"
	"strings"
	"testing"

	utils "github.com/realTristan/hermes/utils"
)

// maxSizeDifference is how many bytes the size can be higher than the encoded size.
const maxSizeDifference = 4

// TestSize checks that the size is the same as the size of the storage map after encoding it.
func TestSize(t *testing.T) {
	for _, count := range []int{0, 1, 2, 60, 127, 128, 300, 3000} {
		for _, shared := range []bool{false, true} {
			t.Run(fmt.Sprintf("records=%d/shared=%t", count, shared), func(t *testing.T) {
				checkSize(t, newSizeCache(t, count, shared))
			})
		}
	}
}

// newSizeCache returns a cache with a number of records. They all have one word in common if shared is true.
func newSizeCache(t *testing.T, count int, shared bool) *Cache {
	t.Helper()

	cache := InitCache()
	if err := cache.FTInit(0, 0, 0); err != nil {
		t.Fatal(err)
	}

	for i := range count {
		text := fmt.Sprintf("word%d %s", i, strings.Repeat("x", i%200))
		if shared {
			text += " shared"
		}

		if err := cache.Set(fmt.Sprint(i), map[string]any{"text": cache.WithFT(text)}); err != nil {
			t.Fatal(err)
		}
	}

	return cache
}

func checkSize(t *testing.T, cache *Cache) {
	t.Helper()

	storage, err := cache.FTStorage()
	if err != nil {
		t.Fatal(err)
	}

	want, err := utils.Size(storage)
	if err != nil {
		t.Fatal(err)
	}

	got, err := cache.FTStorageSize()
	if err != nil {
		t.Fatal(err)
	}

	// The encoded size depends on the order of the map, so it's not always the same
	if got < want || got > want+maxSizeDifference {
		t.Errorf("FTStorageSize() = %d, want %d", got, want)
	}
}

// TestBytesEstimate checks that the estimate is never lower than the real size, because
// the limit wouldn't be noticed otherwise.
func TestBytesEstimate(t *testing.T) {
	cache := newSizeCache(t, 0, false)
	if err := cache.FTSetMaxBytes(20000); err != nil {
		t.Fatal(err)
	}

	for i := range 2000 {
		err := cache.Set(fmt.Sprint(i), map[string]any{"text": cache.WithFT(fmt.Sprintf("shared word%d", i))})

		size := cache.ft.size()
		if size > cache.ft.limits.bytesEstimate {
			t.Fatalf("the size is %d, but the estimate is %d", size, cache.ft.limits.bytesEstimate)
		}

		if size > cache.ft.limits.maxBytes {
			t.Fatalf("the size is %d, but the limit is %d", size, cache.ft.limits.maxBytes)
		}

		if err != nil {
			return
		}
	}

	t.Error("the limit was never reached")
}
