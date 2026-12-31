package ws

import (
	"log"
	"sync"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	utils "github.com/realTristan/hermes/cloud/socket/utils"
)

// Set the router for the socket
func SetRouter(app *fiber.App, cache *hermes.Cache) {
	// Init a new socket
	var socket *Socket = &Socket{
		active: false,
		mutex:  &sync.Mutex{},
	}

	// Middleware
	app.Use("/ws", func(c *fiber.Ctx) error {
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
			if err := c.WriteMessage(websocket.TextMessage, handleMessage(msg, cache)); err != nil {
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
