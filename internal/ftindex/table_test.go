package ftindex

import (
	"math/rand"
	"testing"
)

// TestTable makes random changes to a table, and compares it with a map. A lot of
// the elements have the same hash, so that they end up next to each other.
func TestTable(t *testing.T) {
	const (
		positions = 200
		hashes    = 37
		// The first slots are near the end of the table, so that the elements continue at the start
		firstHash = ^uint64(0) - 5
	)

	var (
		random = rand.New(rand.NewSource(1))
		table  = NewTable(0)
		added  = map[uint32]bool{}
		hashAt = func(position uint32) uint64 {
			return firstHash + uint64(position)%hashes
		}
	)

	for range 5000 {
		position := uint32(random.Intn(positions))
		if added[position] {
			table.Remove(hashAt(position), position, hashAt)
			delete(added, position)
		} else {
			table.Insert(hashAt(position), position, hashAt)
			added[position] = true
		}

		for position := range uint32(positions) {
			_, found := table.Find(hashAt(position), func(other uint32) bool {
				return other == position
			})

			if found != added[position] {
				t.Fatalf("Find(%d) = %t, want %t", position, found, added[position])
			}
		}
	}

	if table.used != len(added) {
		t.Errorf("used = %d, want %d", table.used, len(added))
	}
}
