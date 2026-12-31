package main

import (
	"fmt"
	"log"
	"os"
	"time"

	utils "hermes/utils"

	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	Socket "github.com/realTristan/hermes/cloud/socket"
)

// Command line usage
const (
	serveCommand string = "serve"
	usageMessage string = "incorrect usage. example: ./hermes serve -p {port} [-host {host}]"
)

// Connections that don't send their request in time are closed. These
// don't apply to websockets once they're connected.
const (
	readTimeout time.Duration = 10 * time.Second
	idleTimeout time.Duration = 60 * time.Second
)

// Main function
func main() {
	// Verify that the user is trying to serve the cache
	if !isServeCommand(os.Args) {
		exitWithUsage()
	}

	// Get the arg data
	args, err := utils.GetArgData(os.Args)
	if err != nil || args.Port() == nil {
		exitWithUsage()
	}

	// Initialize the cache and the app
	var (
		cache *hermes.Cache = hermes.InitCache()
		app   *fiber.App    = newApp(args.Network())
	)

	Socket.SetRouter(app, cache)

	// Listen on the host and port
	log.Fatal(app.Listen(args.Address()))
}

// Print how to use the command, and stop the program
func exitWithUsage() {
	fmt.Fprintln(os.Stderr, usageMessage)
	os.Exit(1)
}

// Check if the arguments start with the serve command
func isServeCommand(args []string) bool {
	return len(args) > 1 && args[1] == serveCommand
}

// Initialize a new fiber app that listens on a network
func newApp(network string) *fiber.App {
	return fiber.New(fiber.Config{
		Prefork:      false,
		Network:      network,
		ServerHeader: "hermes",
		ReadTimeout:  readTimeout,
		IdleTimeout:  idleTimeout,
	})
}
