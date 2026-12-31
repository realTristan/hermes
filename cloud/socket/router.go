package ws

import (
	"log"
	"sync"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	utils "github.com/realTristan/hermes/cloud/socket/utils"
)

const (
	// middlewarePath is the path that all of the websocket routes start with.
	middlewarePath string = "/ws"

	// socketPath is the path of the main websocket.
	socketPath string = "/ws/hermes"

	// allowedLocal is the key that the middleware sets if a connection is allowed.
	allowedLocal string = "allowed"
)

// SetRouter is a function that sets the websocket router using the default settings.
// Parameters:
//   - app (*fiber.App): A pointer to a fiber.App struct.
//   - cache (*hermes.Cache): A pointer to a hermes.Cache struct.
//
// Returns:
//   - None
func SetRouter(app *fiber.App, cache *hermes.Cache) {
	SetRouterWithConfig(app, cache, Config{})
}

// SetRouterWithConfig is a function that sets the websocket router.
// Parameters:
//   - app (*fiber.App): A pointer to a fiber.App struct.
//   - cache (*hermes.Cache): A pointer to a hermes.Cache struct.
//   - config (Config): The settings to use.
//
// Returns:
//   - None
func SetRouterWithConfig(app *fiber.App, cache *hermes.Cache, config Config) {
	if config.MaxMessageSize < 1 {
		config.MaxMessageSize = DefaultMaxMessageSize
	}

	var socket *Socket = &Socket{
		active: false,
		mutex:  &sync.Mutex{},
	}

	app.Use(middlewarePath, newMiddleware(socket, &config))
	app.Get(socketPath, websocket.New(newConnHandler(socket, cache, config.MaxMessageSize)))
}

// newMiddleware is a function that returns the handler that checks if a request can connect to the socket.
// Parameters:
//   - socket (*Socket): A pointer to the state of the socket.
//   - config (*Config): A pointer to the settings of the router.
//
// Returns:
//   - fiber.Handler: The middleware.
func newMiddleware(socket *Socket, config *Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Check if the website can connect
		if !config.isAllowedOrigin(c) {
			return fiber.ErrForbidden
		}

		// Check if the socket is active
		if socket.IsActive() {
			return fiber.ErrLocked
		}

		// Check if the request is via socket
		if !websocket.IsWebSocketUpgrade(c) {
			return fiber.ErrUpgradeRequired
		}

		c.Locals(allowedLocal, true)

		return c.Next()
	}
}

// newConnHandler is a function that returns the handler for the websocket connections.
// Parameters:
//   - socket (*Socket): A pointer to the state of the socket.
//   - cache (*hermes.Cache): A pointer to a hermes.Cache struct.
//   - maxMessageSize (int64): The maximum size of a message, in bytes.
//
// Returns:
//   - func(*websocket.Conn): The handler.
func newConnHandler(socket *Socket, cache *hermes.Cache, maxMessageSize int64) func(*websocket.Conn) {
	return func(c *websocket.Conn) {
		// Only one connection can be active at a time. It has to be set to active in
		// here and not in the middleware, because the upgrade could still fail there.
		if !socket.TrySetActive() {
			return
		}
		defer socket.SetInactive()

		c.SetReadLimit(maxMessageSize)
		serveMessages(c, cache)
	}
}

// serveMessages responds to the messages from a connection until it's closed.
func serveMessages(c *websocket.Conn, cache *hermes.Cache) {
	for {
		_, msg, err := c.ReadMessage()
		if err != nil {
			logReadError(err)

			return
		}

		var response []byte = handleMessage(msg, cache)
		if err := writeResponse(c, response); err != nil {
			log.Println("write:", err)

			return
		}
	}
}

// logReadError logs an error from reading a message, unless the connection was closed.
func logReadError(err error) {
	if !utils.IsSocketCloseError(err) {
		log.Println("read:", err)
	}
}

// writeResponse sends a response to the client.
func writeResponse(c *websocket.Conn, response []byte) error {
	var deadline time.Time = time.Now().Add(writeTimeout)
	if err := c.SetWriteDeadline(deadline); err != nil {
		return err
	}

	return c.WriteMessage(websocket.TextMessage, response)
}

// handleMessage calls the function that a message asks for, and returns the response.
func handleMessage(msg []byte, cache *hermes.Cache) []byte {
	// Get the data
	p, err := utils.ParseParams(msg)
	if err != nil {
		return utils.Error(err)
	}

	// Get the function
	name, err := p.GetFunction()
	if err != nil {
		return utils.Error(err)
	}

	// Check if the function exists
	function, ok := Functions[name]
	if !ok {
		return utils.Error("function not found")
	}

	return function(p, cache)
}
