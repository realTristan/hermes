package utils

import (
	"errors"
	"net"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// The cache doesn't have a password, so don't let
// other computers connect unless it was asked for
const defaultHost string = "127.0.0.1"

// The index of the first argument after the serve command
const firstArgIndex int = 2

// The separator between the host and the port
const portSeparator string = ":"

// The separator in an IPv6 address. Other hosts never contain it
const ipv6Separator string = ":"

// The error for a port that is missing or isn't a number
var errInvalidPort error = errors.New("invalid port")

// Data struct
type Data struct {
	host string
	port any
}

// Get the port
func (d *Data) Port() any {
	return d.port
}

// Get the host
func (d *Data) Host() string {
	return d.host
}

// Get the address to listen on
func (d *Data) Address() string {
	port, _ := d.port.(string)

	return net.JoinHostPort(d.host, strings.TrimPrefix(port, portSeparator))
}

// Get the network to listen on. Fiber only uses IPv4 by default, which
// doesn't work if the host is an IPv6 address.
func (d *Data) Network() string {
	if strings.Contains(d.host, ipv6Separator) {
		return fiber.NetworkTCP
	}

	return fiber.NetworkTCP4
}

// Get the argument data in a struct
func GetArgData(args []string) (*Data, error) {
	var data *Data = &Data{
		host: defaultHost,
		port: nil,
	}

	for i := firstArgIndex; i < len(args); i++ {
		var isUsed, err = data.setArg(args[i], args[i+1:])
		if err != nil {
			return data, err
		}

		// Skip the value of the argument
		if isUsed {
			i++
		}
	}

	return data, nil
}

// Set the data from an argument, using the first of the values that come after it.
// Returns whether the value was used, which is false for unknown arguments.
func (d *Data) setArg(name string, values []string) (bool, error) {
	switch name {
	case "-host":
		return true, d.setHost(values)
	case "-port", "-p":
		return true, d.setPort(values)
	}

	return false, nil
}

// Set the host
func (d *Data) setHost(values []string) error {
	if len(values) == 0 || len(values[0]) == 0 {
		return errors.New("invalid host")
	}

	d.host = values[0]

	return nil
}

// Set the port. It always starts with a separator.
func (d *Data) setPort(values []string) error {
	if len(values) == 0 {
		return errInvalidPort
	}

	var port string = strings.ReplaceAll(values[0], portSeparator, "")

	d.port = portSeparator + port

	if !isNum(port) {
		return errInvalidPort
	}

	return nil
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
