package main

import (
    "github.com/gofiber/fiber/v2"
    "github.com/joho/godotenv"
    "log"
)

func main() {
    godotenv.Load()
    app := fiber.New()
    app.Get("/health", func(c *fiber.Ctx) error {
        return c.JSON(fiber.Map{
            "status": "ok",
            "nhims":  "running on Mac",
        })
    })
    log.Println("NHIMS API → http://localhost:8080")
    app.Listen(":8080")
}
