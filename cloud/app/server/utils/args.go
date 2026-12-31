package utils

import (
	"errors"
	"net"
	"strings"
)

// Data struct
type Data struct {
	host string
	port any
}

// Get the port
func (d *Data) Port() any {
	var copy any = d.port
	return copy
}

// Get the host
func (d *Data) Host() string {
	return d.host
}

// Get the address to listen on
func (d *Data) Address() string {
	port, _ := d.port.(string)
	return net.JoinHostPort(d.host, strings.TrimPrefix(port, ":"))
}

// Get the argument data in a struct
func GetArgData(args []string) (*Data, error) {
	var data *Data = &Data{
		// The cache doesn't have a password, so don't let
		// other computers connect unless it was asked for
		host: "127.0.0.1",
		port: nil,
	}

	// Iterate over the args
	for i := 2; i < len(args); i++ {
		// Host arg
		if args[i] == "-host" {
			if i+1 >= len(args) || len(args[i+1]) == 0 {
				return data, errors.New("invalid host")
			}
			data.host = args[i+1]

			// Increment i then continue
			i = i + 1
			continue
		}

		// Port arg
		if args[i] == "-port" || args[i] == "-p" {
			if i+1 >= len(args) {
				return data, errors.New("invalid port")
			}

			// Add a ':' to the port
			data.port = ":" + strings.ReplaceAll(args[i+1], ":", "")

			// If all past index 1 isnt a number
			if !isNum(data.port.(string)[1:]) {
				return data, errors.New("invalid port")
			}

			// Increment i then continue
			i = i + 1
			continue
		}
	}
	return data, nil
}

// Check if a string is a number
func isNum(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
