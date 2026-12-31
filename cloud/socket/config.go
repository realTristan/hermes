package ws

import (
	"net"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// DefaultMaxMessageSize is the maximum message size, in bytes, if none is set.
const DefaultMaxMessageSize int64 = 32 * 1024 * 1024

// writeTimeout is how long a client can take to receive a response. Without
// it, a client that never reads would keep the only connection busy.
const writeTimeout time.Duration = 30 * time.Second

// anyOrigin is the allowed origin that lets every website connect.
const anyOrigin string = "*"

// Config is a struct that contains the optional settings for the websocket router.
type Config struct {
	// The maximum size of a message, in bytes. The connection is closed if a client
	// sends a bigger one. DefaultMaxMessageSize is used if this is less than one.
	MaxMessageSize int64

	// The websites that can connect using a browser, for example "https://example.com".
	// Use "*" to allow all of them. If this is empty, then only websites
	// that are on the same host as the server can connect. For connections to
	// a loopback address, that host also has to be localhost or a loopback address.
	// Clients that don't send an Origin header can always connect.
	AllowedOrigins []string
}

// isAllowedOrigin checks if the website that sent a request is allowed to connect. Browsers let every
// website connect to every websocket server, including the ones that are only running on localhost.
func (config *Config) isAllowedOrigin(c *fiber.Ctx) bool {
	var origin string = c.Get(fiber.HeaderOrigin)
	if len(origin) == 0 {
		return true
	}

	if len(config.AllowedOrigins) > 0 {
		return config.isInAllowedOrigins(origin)
	}

	return isSameHost(origin, string(c.Context().Host()), c.Context().LocalIP().IsLoopback())
}

// isInAllowedOrigins checks if a website is in the list of allowed origins.
func (config *Config) isInAllowedOrigins(origin string) bool {
	return slices.ContainsFunc(config.AllowedOrigins, func(allowed string) bool {
		return allowed == anyOrigin || strings.EqualFold(allowed, origin)
	})
}

// isSameHost checks if a website is on the same host as the server. A website can point its own domain
// to a loopback address, so only the local hosts are the same for a connection to one.
func isSameHost(origin string, host string, isLoopback bool) bool {
	u, err := url.Parse(origin)
	if err != nil || len(u.Host) == 0 {
		return false
	}

	if isLoopback && !isLocalHost(u.Hostname()) {
		return false
	}

	return strings.EqualFold(u.Host, host)
}

// isLocalHost checks if a hostname always belongs to the computer that is using it.
func isLocalHost(hostname string) bool {
	return strings.EqualFold(hostname, "localhost") || net.ParseIP(hostname).IsLoopback()
}
