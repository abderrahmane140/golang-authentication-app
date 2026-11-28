
package main

import (
    "log"

    "github.com/gofiber/fiber/v2"
    "github.com/joho/godotenv"
	"go_auth/database"
)

func main() {
    _ = godotenv.Load()

    database.Connect()

    app := fiber.New()

    app.Get("/", func(c *fiber.Ctx) error {
        return c.SendString("Server is running!")
    })

    log.Fatal(app.Listen(":8000"))
}