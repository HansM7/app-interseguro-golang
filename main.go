package main

import (
	"log"
	"go-api/handlers"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	app := fiber.New()

	app.Use(cors.New(cors.Config{
    AllowOrigins:     "https://app-interseguro-frontend.vercel.app/",
    AllowCredentials: true,
    AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
    AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
	}))

	app.Post("/matrix/qr", handlers.QRHandler)

	log.Fatal(app.Listen(":5000"))
}