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

	// Init a new socket
	var socket *Socket = &Socket{
		active: false,
		mutex:  &sync.Mutex{},
	}

	// Middleware
	app.Use("/ws", func(c *fiber.Ctx) error {
		// Check if the website can connect
		if !config.isAllowedOrigin(c) {
			return fiber.ErrForbidden
		}

		// Check if the socket is active
		if socket.IsActive() {
			return fiber.ErrLocked
		}

		// Check if the request is via socket
		if websocket.IsWebSocketUpgrade(c) {
			// Allow Locals
			c.Locals("allowed", true)

			// Return the next handler
			return c.Next()
		}

		// Return an error
		return fiber.ErrUpgradeRequired
	})

	// Main websocket handler
	app.Get("/ws/hermes", websocket.New(func(c *websocket.Conn) {
		// Only one connection can be active at a time. It has to be set to active in
		// here and not in the middleware, because the upgrade could still fail there.
		if !socket.TrySetActive() {
			return
		}
		defer socket.SetInactive()
		c.SetReadLimit(config.MaxMessageSize)

		for {
			// Read the message
			_, msg, err := c.ReadMessage()
			if err != nil {
				if !utils.IsSocketCloseError(err) {
					log.Println("read:", err)
				}
				return
			}

			// Send the response
			var response []byte = handleMessage(msg, cache)
			if err := c.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
				log.Println("write:", err)
				return
			}
			if err := c.WriteMessage(websocket.TextMessage, response); err != nil {
				log.Println("write:", err)
				return
			}
		}
	}))
}

// handleMessage calls the function that a message asks for, and returns the response.
func handleMessage(msg []byte, cache *hermes.Cache) []byte {
	// Get the data
	p, err := utils.ParseParams(msg)
	if err != nil {
		return utils.Error(err)
	}

	// Get the function
	function, err := p.GetFunction()
	if err != nil {
		return utils.Error(err)
	}

	// Check if the function exists
	if fn, ok := Functions[function]; ok {
		return fn(p, cache)
	}
	return utils.Error("function not found")
}
