package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	app := fiber.New()

	// CORS middleware
	origin := os.Getenv("CORS_ORIGIN")
	if origin == "" {
		origin = "https://rs.nirmalsavinda.online"
	}
	app.Use(cors.New(cors.Config{
		AllowOrigins: origin,
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Authorization,Content-Type",
	}))

	app.Get("/api/user/me", func(c *fiber.Ctx) error {
		// Print body
		body := c.Body()
		log.Printf("Request Body: %s", string(body))

		// Print headers
		headers := c.GetReqHeaders()
		log.Printf("Request Headers: %+v", headers)

		return c.JSON(fiber.Map{
			"message": "Body and headers printed to console",
		})
	})

	app.Post("/api/user/validate", func(c *fiber.Ctx) error {
		body := c.Body()
		headers := c.GetReqHeaders()

		// log
		log.Printf("Request Body: %s", string(body))
		log.Printf("Request Headers: %+v", headers)

		return c.JSON(fiber.Map{
			"body":    string(body),
			"headers": headers,
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Fatal(app.Listen(":" + port))
}
