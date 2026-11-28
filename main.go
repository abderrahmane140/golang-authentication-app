package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main(){

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}


	app := fiber.New()


	app.Get("/", func(c *fiber.Ctx) error{
		return c.SendString("Server is running!")
	})

	log.Fatal(app.Listen(":8000"))
}