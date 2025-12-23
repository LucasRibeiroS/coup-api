package server

import (
	"coup-backend/internal/game"
	"log"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func Start() {
	hub := game.NewHub()

	// Fiber setup
	app := fiber.New()
	app.Use(cors.New())
	app.Use(compress.New())

	// Game creation endpoint
	app.Post("/games", func(c *fiber.Ctx) error {
		gameID := hub.CreateGame()

		return c.JSON(fiber.Map{"gameId": gameID})
	})

	app.Post("/games/:gameId/start", func(c *fiber.Ctx) error {
		gameId := c.Params("gameId")
		g, exists := hub.GetGame(gameId)
		if !exists {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Game not found"})
		}

		err := g.Start()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"status": "Game started"})
	})

	// WebSocket to upgrade connection for real-time communication
	// This also creates a new Player and adds it to the Game
	app.Get("/games/:gameId/lobby", websocket.New(func(c *websocket.Conn) {
		username := c.Query("username")
		if username == "" {
			log.Printf("Error: username not provided")
			c.WriteJSON(fiber.Map{"error": "Username is required"})
			c.Close()
			return
		}

		player, err := hub.CreatePlayer(username, c.Params("gameId"), c)
		if err != nil {
			log.Printf("Error creating player: %v", err)
			c.WriteJSON(fiber.Map{"error": err.Error()})
			c.Close()
			return
		}

		player.HandleWs()
	}))

	log.Println("Servidor iniciado na porta :8080")
	log.Fatal(app.Listen(":8080"))
}
