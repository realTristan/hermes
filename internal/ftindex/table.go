package ftindex

const (
	// minTableSize is the smallest number of slots in a table. It has to be a power of two.
	minTableSize int = 8

	// A table grows when more than maxLoadNumerator / maxLoadDenominator of its slots are used.
	maxLoadNumerator   int = 3
	maxLoadDenominator int = 4

	// growthFactor is how many times bigger a table gets when it grows.
	growthFactor int = 2
)

// Table is a hash table that maps the elements of a slice to their position in it. It doesn't
// store the elements, which makes it a lot smaller than a map.
type Table struct {
	// The positions, plus one. The slot is empty if it's zero.
	slots []uint32
	used  int
}

// NewTable is a function that creates a table with enough room for a number of elements.
// Parameters:
//   - capacity (int): The number of elements.
//
// Returns:
//   - Table: The empty table.
func NewTable(capacity int) Table {
	var size int = minTableSize

	for size*maxLoadNumerator < capacity*maxLoadDenominator {
		size *= growthFactor
	}

	return Table{slots: make([]uint32, size)}
}

// Find is a method of the Table struct that looks for an element.
// Parameters:
//   - hash (uint64): The hash of the element.
//   - matches (func(position uint32) bool): Checks if the element at a position is the right one.
//
// Returns:
//   - uint32: The position of the element.
//   - bool: false if the element isn't in the table.
func (t *Table) Find(hash uint64, matches func(position uint32) bool) (uint32, bool) {
	var mask uint64 = uint64(len(t.slots) - 1) //nolint:gosec // it always has slots

	for slot := hash & mask; t.slots[slot] != 0; slot = (slot + 1) & mask {
		var position uint32 = t.slots[slot] - 1
		if matches(position) {
			return position, true
		}
	}

	return 0, false
}

// Insert is a method of the Table struct that adds an element that isn't in the table yet.
// Parameters:
//   - hash (uint64): The hash of the element.
//   - position (uint32): The position of the element.
//   - hashAt (func(position uint32) uint64): Returns the hash of another element, which is needed if the table has to grow.
//
// Returns:
//   - None
func (t *Table) Insert(hash uint64, position uint32, hashAt func(position uint32) uint64) {
	if (t.used+1)*maxLoadDenominator > len(t.slots)*maxLoadNumerator {
		t.grow(hashAt)
	}

	t.used++

	t.place(hash, position)
}

// grow moves the elements to a bigger table.
func (t *Table) grow(hashAt func(position uint32) uint64) {
	var old []uint32 = t.slots

	t.slots = make([]uint32, len(old)*growthFactor)

	for _, value := range old {
		if value != 0 {
			t.place(hashAt(value-1), value-1)
		}
	}
}

// place stores a position in the first empty slot.
func (t *Table) place(hash uint64, position uint32) {
	var (
		mask uint64 = uint64(len(t.slots) - 1) //nolint:gosec // it always has slots
		slot uint64 = hash & mask
	)

	for t.slots[slot] != 0 {
		slot = (slot + 1) & mask
	}

	t.slots[slot] = position + 1
}

// Remove is a method of the Table struct that removes an element.
// Parameters:
//   - hash (uint64): The hash of the element.
//   - position (uint32): The position of the element. It has to be in the table.
//   - hashAt (func(position uint32) uint64): Returns the hash of another element.
//
// Returns:
//   - None
func (t *Table) Remove(hash uint64, position uint32, hashAt func(position uint32) uint64) {
	var (
		mask uint64 = uint64(len(t.slots) - 1) //nolint:gosec // it always has slots
		gap  uint64 = hash & mask
	)

	for t.slots[gap] != position+1 {
		gap = (gap + 1) & mask
	}

	// Looking for an element stops at an empty slot, so the ones after the gap have
	// to move into it, unless that would put them before their first slot
	for slot := (gap + 1) & mask; t.slots[slot] != 0; slot = (slot + 1) & mask {
		var first uint64 = hashAt(t.slots[slot]-1) & mask

		if (slot-first)&mask < (slot-gap)&mask {
			continue
		}

		t.slots[gap] = t.slots[slot]
		gap = slot
	}

	t.slots[gap] = 0
	t.used--
}
