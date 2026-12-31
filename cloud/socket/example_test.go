package ws_test

import (
	"log"

	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	socket "github.com/realTristan/hermes/cloud/socket"
)

// This starts a websocket server at ws://localhost:3000/ws/hermes.
func ExampleSetRouter() {
	app := fiber.New()
	socket.SetRouter(app, hermes.InitCache())

	log.Fatal(app.Listen("localhost:3000"))
}
