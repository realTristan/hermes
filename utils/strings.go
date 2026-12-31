package utils

import (
	"strings"
	"unicode"
)

// asciiCaseOffset is the difference between a lowercase ASCII letter and its uppercase version.
const asciiCaseOffset byte = 'a' - 'A'

const (
	// chunkSize is the number of bytes that isASCII checks at once.
	chunkSize int = 8

	// nonASCIIBits has the highest bit of every byte in a chunk, which is only set if it's not an ASCII character.
	nonASCIIBits uint64 = 0x8080808080808080
)

// IsAlphaNumChar is a function that checks if a given byte is an ASCII letter or digit.
// Parameters:
//   - c (byte): The byte to check.
//
// Returns:
//   - bool: true if the byte is an alphanumeric character, false otherwise.
func IsAlphaNumChar(c byte) bool {
	var (
		isUpper bool = c >= 'A' && c <= 'Z'
		isLower bool = c >= 'a' && c <= 'z'
		isDigit bool = c >= '0' && c <= '9'
	)

	return isUpper || isLower || isDigit
}

// isAlphaNumRune is the unicode version of IsAlphaNumChar. Combining marks are
// included so that accented words aren't split in the middle.
func isAlphaNumRune(r rune) bool {
	if r <= unicode.MaxASCII {
		return IsAlphaNumChar(byte(r)) //nolint:gosec // r is ASCII
	}

	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

// IsAlphaNum is a function that checks if a given string consists entirely of alphanumeric characters.
// Parameters:
//   - s (string): The string to check.
//
// Returns:
//   - bool: true if the string consists entirely of alphanumeric characters, false otherwise.
func IsAlphaNum(s string) bool {
	for _, r := range s {
		if !isAlphaNumRune(r) {
			return false
		}
	}

	return true
}

// TrimNonAlphaNum is a function that removes non-alphanumeric characters from the beginning and end of a given string.
// Parameters:
//   - s (string): The string to trim.
//
// Returns:
//   - string: The trimmed string.
func TrimNonAlphaNum(s string) string {
	return strings.TrimFunc(s, func(r rune) bool {
		return !isAlphaNumRune(r)
	})
}

// SplitByAlphaNum is a function that splits a given string around every character that
// isn't alphanumeric, a dash, or a period.
// Parameters:
//   - s (string): The string to split.
//
// Returns:
//   - []string: A slice of the remaining words.
func SplitByAlphaNum(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return r != '-' && r != '.' && !isAlphaNumRune(r)
	})
}

// Words is a function that splits a string into the lowercase words that get stored in a full-text index.
// Words that appear more than once are returned more than once.
// Parameters:
//   - s (string): The string to split.
//   - minWordLength (int): Words with fewer bytes than this are left out.
//
// Returns:
//   - []string: The words, in the order that they appear in.
func Words(s string, minWordLength int) []string {
	var words []string = []string{}

	for _, field := range strings.Fields(strings.ToLower(s)) {
		for _, word := range SplitByAlphaNum(TrimNonAlphaNum(field)) {
			if len(word) >= minWordLength {
				words = append(words, word)
			}
		}
	}

	return words
}

// NormalizeQuery is a function that lowercases a string and collapses its whitespace into single spaces.
// Parameters:
//   - s (string): The string to normalize.
//
// Returns:
//   - string: The normalized string. It is empty if the string only contains whitespace.
func NormalizeQuery(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}

// ContainsPhrase is a function that checks if a value contains a query, ignoring case and extra whitespace.
// Parameters:
//   - value (string): The value to search in.
//   - query (string): The query to search for. It must already be normalized using NormalizeQuery.
//
// Returns:
//   - bool: true if the query is found in the value, false otherwise.
func ContainsPhrase(value string, query string) bool {
	if len(query) == 0 {
		return true
	}

	if isASCII(query) && containsASCIIPhrase(value, query) {
		return true
	}

	// Other characters can also be lowercased to ASCII letters, or count as whitespace, so
	// that can only be seen in the normalized value
	return !isASCII(value) && strings.Contains(NormalizeQuery(value), query)
}

// containsASCIIPhrase is a faster version of ContainsPhrase that doesn't have to normalize the
// value. It only recognizes the ASCII characters in it.
func containsASCIIPhrase(value string, query string) bool {
	// Most of the values in a search are a lot shorter than this
	if len(value) < len(query) {
		return false
	}

	var (
		anchor int  = findAnchor(query)
		lower  byte = query[anchor]
		upper  byte = toUpperASCII(lower)
	)

	if hasPhraseWithAnchor(value, query, anchor, lower) {
		return true
	}

	// Characters that aren't letters only have to be searched for once
	return upper != lower && hasPhraseWithAnchor(value, query, anchor, upper)
}

// findAnchor returns the index of the least common letter in the first word of a query. There are fewer
// positions to check when searching for that one.
func findAnchor(query string) int {
	var anchor int = 0

	for i := 1; i < len(query) && query[i] != ' '; i++ {
		if letterRanks[query[i]] < letterRanks[query[anchor]] {
			anchor = i
		}
	}

	return anchor
}

// letterRanks has a higher number for the letters that are more common in English. It's zero for everything else.
var letterRanks [256]byte = newLetterRanks("zqjxkvbywgpfmucdlhrsnioate")

// newLetterRanks creates the ranks from the letters, ordered from the least to the most common one.
func newLetterRanks(letters string) [256]byte {
	var ranks [256]byte

	for i := range len(letters) {
		ranks[letters[i]] = byte(i)
	}

	return ranks
}

// hasPhraseWithAnchor tries to match a normalized ASCII query at every position of a value where
// the letter at the anchor is found. The rest of the query is matched without looking at the case.
func hasPhraseWithAnchor(value string, query string, anchor int, letter byte) bool {
	for len(value) >= len(query) {
		var i int = strings.IndexByte(value[anchor:], letter)
		if i < 0 {
			return false
		}

		if hasPhrasePrefix(value[i:], query) {
			return true
		}

		value = value[i+1:]
	}

	return false
}

// hasPhrasePrefix checks if a value starts with a normalized ASCII query, ignoring case
// and extra whitespace.
func hasPhrasePrefix(value string, query string) bool {
	var position int = 0

	for i := 0; i < len(query); i++ {
		if position >= len(value) || !matchesQueryChar(value[position], query[i]) {
			return false
		}

		position++

		if query[i] == ' ' {
			position = skipSpaces(value, position)
		}
	}

	return true
}

// matchesQueryChar checks if a byte is the same as one from a normalized ASCII query, ignoring
// case. A space matches every whitespace character.
func matchesQueryChar(c byte, queryChar byte) bool {
	if queryChar == ' ' {
		return isASCIISpace(c)
	}

	return toLowerASCII(c) == queryChar
}

// skipSpaces returns the index of the first byte that isn't whitespace, starting from the provided index.
func skipSpaces(s string, from int) int {
	for from < len(s) && isASCIISpace(s[from]) {
		from++
	}

	return from
}

// isASCII checks if a string only contains ASCII characters. It checks multiple bytes
// at once, because it's called for every value in a search.
func isASCII(s string) bool {
	for len(s) >= chunkSize {
		if readChunk(s)&nonASCIIBits != 0 {
			return false
		}

		s = s[chunkSize:]
	}

	for i := 0; i < len(s); i++ {
		if s[i] > unicode.MaxASCII {
			return false
		}
	}

	return true
}

// readChunk returns the first bytes of a string as a number. The compiler turns this into a single read.
func readChunk(s string) uint64 {
	_ = s[chunkSize-1]

	return uint64(s[0]) | uint64(s[1])<<8 | uint64(s[2])<<16 | uint64(s[3])<<24 | //nolint:mnd // the position of each byte
		uint64(s[4])<<32 | uint64(s[5])<<40 | uint64(s[6])<<48 | uint64(s[7])<<56 //nolint:mnd // the position of each byte
}

// isASCIISpace checks if a byte is an ASCII whitespace character.
func isASCIISpace(c byte) bool {
	return c == ' ' || (c >= '\t' && c <= '\r')
}

// toLowerASCII returns the lowercase version of an ASCII letter. Other characters stay the same.
func toLowerASCII(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + asciiCaseOffset
	}

	return c
}

// toUpperASCII returns the uppercase version of an ASCII letter. Other characters stay the same.
func toUpperASCII(c byte) byte {
	if c >= 'a' && c <= 'z' {
		return c - asciiCaseOffset
	}

	return c
}

// RemoveDoubleSpaces is a function that removes double spaces from a given string and returns the modified string.
//
// Deprecated: Hermes doesn't use this anymore. NormalizeQuery handles every kind of whitespace.
//
// Parameters:
//   - s (string): The string to remove double spaces from.
//
// Returns:
//   - string: The modified string with double spaces removed.
func RemoveDoubleSpaces(s string) string {
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}

	return s
}

// Contains is a function that checks if a given string contains another string as a substring.
//
// Deprecated: Use strings.Contains instead.
//
// Parameters:
//   - s1 (string): The string to search for the substring.
//   - s2 (string): The substring to search for in the string.
//
// Returns:
//   - bool: true if the substring is found in the string, false otherwise.
func Contains(s1 string, s2 string) bool {
	return strings.Contains(s1, s2)
}
