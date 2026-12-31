package utils

import (
	"strings"
	"unicode"
)

// IsAlphaNumChar is a function that checks if a given byte is an ASCII letter or digit.
// Parameters:
//   - c (byte): The byte to check.
//
// Returns:
//   - bool: true if the byte is an alphanumeric character, false otherwise.
func IsAlphaNumChar(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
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

	// The fast path below only knows how to compare ASCII letters
	for i := 0; i < len(query); i++ {
		if query[i] > unicode.MaxASCII {
			return strings.Contains(NormalizeQuery(value), query)
		}
	}

	// Try to match the query at every position where its first letter is found
	var (
		lower byte = query[0]
		upper byte = lower
	)
	if lower >= 'a' && lower <= 'z' {
		upper -= 'a' - 'A'
	}
	var nextLower, nextUpper int = indexByteFrom(value, lower, 0), len(value)
	if upper != lower {
		nextUpper = indexByteFrom(value, upper, 0)
	}
	for {
		var i int = min(nextLower, nextUpper)
		if i == len(value) {
			return false
		} else if hasPhrasePrefix(value[i:], query) {
			return true
		} else if i == nextLower {
			nextLower = indexByteFrom(value, lower, i+1)
		} else {
			nextUpper = indexByteFrom(value, upper, i+1)
		}
	}
}

// indexByteFrom returns the index of the first c in s, starting from the provided
// index. It returns the length of s if there is none.
func indexByteFrom(s string, c byte, from int) int {
	if i := strings.IndexByte(s[from:], c); i >= 0 {
		return from + i
	}
	return len(s)
}

// hasPhrasePrefix checks if a value starts with a normalized ASCII query, ignoring case
// and extra whitespace.
func hasPhrasePrefix(value string, query string) bool {
	var i int = 0
	for j := 0; j < len(query); j++ {
		if i >= len(value) {
			return false
		}
		var c byte = value[i]
		i++
		switch {
		case query[j] == ' ':
			if !isASCIISpace(c) {
				return false
			}
			for i < len(value) && isASCIISpace(value[i]) {
				i++
			}
		case c >= 'A' && c <= 'Z':
			if c+('a'-'A') != query[j] {
				return false
			}
		case c != query[j]:
			return false
		}
	}
	return true
}

// isASCIISpace checks if a byte is an ASCII whitespace character.
func isASCIISpace(c byte) bool {
	return c == ' ' || (c >= '\t' && c <= '\r')
}

// RemoveDoubleSpaces is a function that removes double spaces from a given string and returns the modified string.
// Parameters:
//   - s (string): The string to remove double spaces from.
//
// Returns:
//   - string: The modified string with double spaces removed.
func RemoveDoubleSpaces(s string) string {
	for strings.Contains(s, "  ") {
		s = strings.Replace(s, "  ", " ", -1)
	}
	return s
}

// Contains is a function that checks if a given string contains another string as a substring.
// Parameters:
//   - s1 (string): The string to search for the substring.
//   - s2 (string): The substring to search for in the string.
//
// Returns:
//   - bool: true if the substring is found in the string, false otherwise.
func Contains(s1 string, s2 string) bool {
	return strings.Contains(s1, s2)
}
