package utils

import "testing"

func TestGetArgData(t *testing.T) {
	for _, test := range []struct {
		args []string
		port any
		ok   bool
	}{
		{[]string{"hermes", "serve", "-p", "3000"}, ":3000", true},
		{[]string{"hermes", "serve", "-port", ":3000"}, ":3000", true},
		{[]string{"hermes", "serve"}, nil, true},
		{[]string{"hermes"}, nil, true},
		{[]string{"hermes", "serve", "-p"}, nil, false},
		{[]string{"hermes", "serve", "-p", "abc"}, nil, false},
		{[]string{"hermes", "serve", "-p", ""}, nil, false},
	} {
		data, err := GetArgData(test.args)
		if (err == nil) != test.ok || (test.ok && data.Port() != test.port) {
			t.Errorf("GetArgData(%q) = %v, %v", test.args, data.Port(), err)
		}
	}
}
