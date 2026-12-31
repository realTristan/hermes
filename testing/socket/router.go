package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	Socket "github.com/realTristan/hermes/cloud/socket"
)

// The address to listen on
const address string = "localhost:3000"

func main() {
	// Cache and fiber app
	var (
		cache *hermes.Cache = hermes.InitCache()
		app   *fiber.App    = fiber.New()
	)

	// Set the router
	Socket.SetRouter(app, cache)

	// Listen for connections
	log.Fatal(app.Listen(address))
}
