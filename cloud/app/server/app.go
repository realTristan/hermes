package main

import (
	"log"
	"os"
	"time"

	utils "hermes/utils"

	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	Socket "github.com/realTristan/hermes/cloud/socket"
)

// Main function
func main() {
	// Verify that the user is trying to serve the cache
	if len(os.Args) < 2 || os.Args[1] != "serve" {
		panic("incorrect usage. example: ./hermes serve -p {port} [-host {host}]")
	}

	// Get the arg data
	var args, err = utils.GetArgData(os.Args)
	if err != nil || args.Port() == nil {
		panic("incorrect usage. example: ./hermes serve -p {port} [-host {host}]")
	}

	// Initialize the cache
	var cache *hermes.Cache = hermes.InitCache()

	// Initialize a new fiber app
	var app *fiber.App = fiber.New(fiber.Config{
		Prefork:      false,
		ServerHeader: "hermes",

		// Close connections that don't send their request. These
		// don't apply to websockets once they're connected.
		ReadTimeout: 10 * time.Second,
		IdleTimeout: 60 * time.Second,
	})
	Socket.SetRouter(app, cache)

	// Listen on the host and port
	log.Fatal(app.Listen(args.Address()))
}
