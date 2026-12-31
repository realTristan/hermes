package hermes

import "math/bits"

// The size of an index is the number of bytes that the map from copyStorage has after encoding it using the
// gob package. These are the sizes of the parts that are always the same, so that the
// total can be calculated without having to create and encode the map.
const (
	// The message that describes the type of the map
	mapTypeSize int = 14

	// The id of the map type, and a zero
	mapPrefixSize int = 3

	// The name and id of the int type
	intTypeSize int = 5

	// The name and id of the []int type
	sliceTypeSize int = 8

	// The message that describes the []int type, which is only encoded the first time that it's used
	sliceDescriptionSize int = 12

	// The zero that comes before every value
	valuePrefixSize int = 1
)

const (
	// Numbers up to this one are encoded as a single byte
	maxSingleByte uint64 = 127

	bitsPerByte int = 8
)

// size is a method of the FullText struct that returns the size of the index, in bytes. It can be a few bytes
// higher than the result of utils.Size, because that depends on the random order of the map.
func (ft *FullText) size() int {
	var (
		size     int  = mapPrefixSize + numberSize(ft.words.Len())
		hasSlice bool = false
	)

	for word, ids := range ft.words.All() {
		size += withLength(len(word))

		if len(ids) == 1 {
			size += intTypeSize + withLength(valuePrefixSize+ft.indicesSize(ids))

			continue
		}

		size += sliceTypeSize + withLength(valuePrefixSize+numberSize(len(ids))+ft.indicesSize(ids))
		hasSlice = true
	}

	if hasSlice {
		// The description splits the map into two messages, which both start with their length
		size += sliceDescriptionSize + numberSize(size)
	}

	return mapTypeSize + withLength(size)
}

// indicesSize is a method of the FullText struct that returns the encoded size of the indices of multiple records.
func (ft *FullText) indicesSize(ids []uint32) int {
	var size int = 0

	for _, id := range ids {
		// The last bit of a signed number is used for the sign
		size += numberSize(ft.indexOf(id) << 1)
	}

	return size
}

// withLength returns the size of something that is encoded after its length.
func withLength(length int) int {
	return numberSize(length) + length
}

// numberSize returns the encoded size of a number that isn't negative. Big numbers are encoded as
// the number of bytes that they need, followed by those bytes.
func numberSize(number int) int {
	var value uint64 = uint64(number) //nolint:gosec // it isn't negative
	if value <= maxSingleByte {
		return 1
	}

	return 1 + (bits.Len64(value)+bitsPerByte-1)/bitsPerByte
}
