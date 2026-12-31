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

func TestAddress(t *testing.T) {
	for _, test := range []struct {
		args    []string
		want    string
		network string
	}{
		{[]string{"hermes", "serve", "-p", "3000"}, "127.0.0.1:3000", "tcp4"},
		{[]string{"hermes", "serve", "-host", "0.0.0.0", "-p", "3000"}, "0.0.0.0:3000", "tcp4"},
		{[]string{"hermes", "serve", "-p", "3000", "-host", "::1"}, "[::1]:3000", "tcp"},
	} {
		data, err := GetArgData(test.args)
		if err != nil || data.Address() != test.want || data.Network() != test.network {
			t.Errorf("GetArgData(%q) = %v, %v, %v, want %v, %v", test.args, data.Address(), data.Network(), err, test.want, test.network)
		}
	}

	if _, err := GetArgData([]string{"hermes", "serve", "-host"}); err == nil {
		t.Error("expected an error for a missing host")
	}
}
