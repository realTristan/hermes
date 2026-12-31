package hermes

import (
	"hash/maphash"
	"slices"

	"github.com/realTristan/hermes/internal/ftindex"
)

const (
	// Deleted records stay in the list until there are more than this many of them, and
	// they're also more than one out of every maxDeletedRatio records.
	minDeletedRecords int = 64
	maxDeletedRatio   int = 4
)

// record is a cache entry that is in the full-text index.
type record struct {
	key string

	// The entry that's stored in the cache. This is nil if the record was deleted.
	value map[string]any

	// The names of the full-text fields. They're plain strings in the value, so
	// this is the only way to find them again.
	fields []string

	// The index that was assigned to the cache key
	index int
}

// isDeleted checks if the record was deleted.
func (r *record) isDeleted() bool {
	return r.value == nil
}

// recordList is an ordered list of records. The ids in the full-text index are the positions in this list.
type recordList struct {
	items  []record
	length int
	table  ftindex.Table
	seed   maphash.Seed
}

// newRecordList creates an empty list with enough room for a number of records.
func newRecordList(capacity int) recordList {
	return recordList{
		items: make([]record, 0, capacity),
		table: ftindex.NewTable(capacity),
		seed:  maphash.MakeSeed(),
	}
}

// Entry returns the cache entry that belongs to an id.
func (l *recordList) Entry(id uint32) map[string]any {
	return l.items[id].value
}

// Entries returns the cache entries that belong to a slice of ids, in the same order.
func (l *recordList) Entries(ids []uint32) []map[string]any {
	var entries []map[string]any = make([]map[string]any, len(ids))

	for i, id := range ids {
		entries[i] = l.items[id].value
	}

	return entries
}

// IDs returns the ids of the records that weren't deleted, in ascending order.
func (l *recordList) IDs() []uint32 {
	var ids []uint32 = make([]uint32, 0, l.length)

	for i := range l.items {
		if !l.items[i].isDeleted() {
			ids = append(ids, uint32(i))
		}
	}

	return ids
}

// find returns the id of a cache key, or false if it isn't in the list.
func (l *recordList) find(key string) (uint32, bool) {
	return l.table.Find(maphash.String(l.seed, key), func(id uint32) bool {
		return l.items[id].key == key
	})
}

// add adds a record to the end of the list, and returns its id.
func (l *recordList) add(item record) uint32 {
	var id uint32 = uint32(len(l.items)) //nolint:gosec // this many records would never fit in memory

	l.items = append(l.items, item)
	l.length++
	l.table.Insert(l.hashAt(id), id, l.hashAt)

	return id
}

// hashAt returns the hash of the key that belongs to an id.
func (l *recordList) hashAt(id uint32) uint64 {
	return maphash.String(l.seed, l.items[id].key)
}

// delete deletes a record. The ids of the other records don't change.
func (l *recordList) delete(id uint32) {
	l.table.Remove(l.hashAt(id), id, l.hashAt)
	l.items[id] = record{}
	l.length--
}

// hasTooManyDeleted checks if the deleted records are taking up too much memory.
func (l *recordList) hasTooManyDeleted() bool {
	var deleted int = len(l.items) - l.length

	return deleted > minDeletedRecords && deleted*maxDeletedRatio > len(l.items)
}

// compact removes the deleted records from the list. It returns the new id for each of the current ones.
func (l *recordList) compact() []uint32 {
	var (
		compacted recordList = newRecordList(l.length)
		newIDs    []uint32   = make([]uint32, len(l.items))
	)

	for i, item := range l.items {
		if !item.isDeleted() {
			newIDs[i] = compacted.add(item)
		}
	}

	*l = compacted

	return newIDs
}

// shareFields returns the field names from the last record if they're the same. Most of the entries
// in a cache have the same fields, so this way they don't all need their own slice.
func (l *recordList) shareFields(fields []string) []string {
	if len(l.items) > 0 {
		var last []string = l.items[len(l.items)-1].fields
		if slices.Equal(last, fields) {
			return last
		}
	}

	return slices.Clip(fields)
}
