package utils

import (
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

func TestWords(t *testing.T) {
	for _, test := range []struct {
		value string
		min   int
		want  []string
	}{
		{"", 1, []string{}},
		{" -- ", 1, []string{}},
		{"Hello,  World!", 3, []string{"hello", "world"}},
		{"a bc def", 2, []string{"bc", "def"}},
		{"(CS135) 3B", 1, []string{"cs135", "3b"}},
		{"and/or non-credit e.g.", 1, []string{"and", "or", "non-credit", "e.g"}},
		{"line\nbreak\ttab", 1, []string{"line", "break", "tab"}},
		{"Montréal “café”", 1, []string{"montréal", "café"}},
	} {
		if got := Words(test.value, test.min); !reflect.DeepEqual(got, test.want) {
			t.Errorf("Words(%q, %d) = %q, want %q", test.value, test.min, got, test.want)
		}
	}
}

func TestIsAlphaNum(t *testing.T) {
	// U+0141 ends with the same byte as the letter A
	for value, want := range map[string]bool{"abc123": true, "é": true, "\u0141": true, "a b": false, "\u2041": false} {
		if got := IsAlphaNum(value); got != want {
			t.Errorf("IsAlphaNum(%q) = %t, want %t", value, got, want)
		}
	}
}

func TestContains(t *testing.T) {
	for _, test := range []struct {
		s1, s2 string
		want   bool
	}{
		{"microcomputer", "computer", true},
		{"computer", "comp", true},
		{"computer", "computer", true},
		{"comp", "computer", false},
		{"computer", "", true},
		{"", "", true},
	} {
		if got := Contains(test.s1, test.s2); got != test.want {
			t.Errorf("Contains(%q, %q) = %t, want %t", test.s1, test.s2, got, test.want)
		}
	}
}

// TestContainsPhrase compares ContainsPhrase with normalizing the value first.
func TestContainsPhrase(t *testing.T) {
	const letters = "aAbB1. \t\né"

	random := func(length int) string {
		var s strings.Builder
		for i := 0; i < length; i++ {
			s.WriteRune([]rune(letters)[rand.Intn(len([]rune(letters)))])
		}

		return s.String()
	}
	for i := 0; i < 50000; i++ {
		value, query := random(rand.Intn(20)), NormalizeQuery(random(rand.Intn(5)))
		if got, want := ContainsPhrase(value, query), strings.Contains(NormalizeQuery(value), query); got != want {
			t.Fatalf("ContainsPhrase(%q, %q) = %t, want %t", value, query, got, want)
		}
	}
}

// TestContainsPhraseUnicode checks characters where only the normalized version matches the query.
func TestContainsPhraseUnicode(t *testing.T) {
	for _, test := range []struct {
		value, query string
	}{
		{"computer\u00a0science", "computer science"},
		{"computer\u3000 science", "computer science"},
		{"400 \u212Aelvin", "kelvin"},
	} {
		if !ContainsPhrase(test.value, test.query) {
			t.Errorf("ContainsPhrase(%q, %q) = false", test.value, test.query)
		}
	}
}

// FuzzContainsPhrase compares the result with searching in the normalized value.
func FuzzContainsPhrase(f *testing.F) {
	f.Add("Intro to  Computer\tScience", "to computer")
	f.Add("computer\u00a0science", "computer science")
	f.Add("\u0130stanbul", "i")
	f.Add("caf\u00e9", "\u00e9")

	f.Fuzz(func(t *testing.T, value string, query string) {
		query = NormalizeQuery(query)

		want := strings.Contains(NormalizeQuery(value), query)
		if got := ContainsPhrase(value, query); got != want {
			t.Errorf("ContainsPhrase(%q, %q) = %t, want %t", value, query, got, want)
		}
	})
}

// FuzzWords checks the words that are returned for any text.
func FuzzWords(f *testing.F) {
	f.Add("Intro to C++ (part-2), v1.5!", 3)
	f.Add("caf\u00e9 \u0130 \xff", 0)

	f.Fuzz(func(t *testing.T, text string, minWordLength int) {
		lower := strings.ToLower(text)

		for _, word := range Words(text, minWordLength) {
			if len(word) < minWordLength {
				t.Errorf("%q is too short", word)
			}

			if len(word) == 0 || len(strings.Fields(word)) != 1 {
				t.Errorf("%q is not a word", word)
			}

			if !strings.Contains(lower, word) {
				t.Errorf("%q is not in %q", word, lower)
			}
		}
	})
}
