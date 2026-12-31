package ftindex

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeFile(t *testing.T, content string) string {
	t.Helper()

	file := filepath.Join(t.TempDir(), "data.json")
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	return file
}

func TestLoadArray(t *testing.T) {
	text := `{"$hermes.full_text": true, "$hermes.value": "hello"}`

	for content, want := range map[string][]map[string]any{
		`[]`:                    {},
		` null `:                {},
		`[null]`:                {nil},
		`[{"a": 1}, {}]`:        {{"a": 1.0}, {}},
		`[{"a": ` + text + `}]`: {{"a": fullText("hello")}},
	} {
		got, err := LoadArray(writeFile(t, content))
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("LoadArray(%s) = %v, %v, want %v", content, got, err, want)
		}
	}
}

func TestLoadObject(t *testing.T) {
	for content, want := range map[string]map[string]map[string]any{
		`{}`:                          {},
		`null`:                        {},
		`{"k\u0065y": {"a": "b"}}`:    {"key": {"a": "b"}},
		`{"a": {"b": []}, "c": null}`: {"a": {"b": []any{}}, "c": nil},
	} {
		got, err := LoadObject(writeFile(t, content))
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("LoadObject(%s) = %v, %v, want %v", content, got, err, want)
		}
	}
}

func TestLoadInvalid(t *testing.T) {
	for _, content := range []string{
		``, ` `, `{`, `[`, `[{}`, `{"a"`, `{"a": {}`, `[1]`, `{"a": 1}`, `"a"`, `1`, `[] []`, `{} x`, `[{},]`, `nul`,
	} {
		file := writeFile(t, content)

		if _, err := LoadArray(file); err == nil {
			t.Errorf("LoadArray(%q) didn't return an error", content)
		}

		if _, err := LoadObject(file); err == nil {
			t.Errorf("LoadObject(%q) didn't return an error", content)
		}
	}

	if _, err := LoadArray(filepath.Join(t.TempDir(), "missing.json")); !os.IsNotExist(err) {
		t.Errorf("LoadArray() = %v for a missing file", err)
	}
}
