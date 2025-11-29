package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"

	"go-qr-service/qr"
	"go-qr-service/auth"
)

func main() {
	_ = godotenv.Load()

	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET,POST,OPTIONS",
	}))

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	app.Get("/token", auth.GenerateToken)
	app.Post("/token", auth.GenerateToken)

	app.Post("/api/v1/qr", auth.Protected(), qr.HandleQROnly)
	app.Post("/api/v1/qr-with-stats", auth.Protected(), qr.HandleQRWithStats)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Go QR service listening on :%s", port)
	log.Fatal(app.Listen(":" + port))
}
