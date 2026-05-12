package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"

	"nhims/internal/auth"
	"nhims/internal/middleware"
)

func main() {
	godotenv.Load()

	dsn := fmt.Sprintf("sqlserver://%s:%s@%s:%s?database=%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_SERVER"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)
	db, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("DB connection failed: %v", err)
	}
	log.Println("SQL Server connected")

	app := fiber.New()
	app.Use(recover.New())
	app.Use(cors.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "nhims": "running"})
	})

	// Public routes — no JWT required
	public := app.Group("/api/v1")
	auth.RegisterRoutes(public, db)

	// Protected routes — JWT required
	_ = app.Group("/api/v1", middleware.Protected())

	log.Println("NHIMS API → http://localhost:8080")
	log.Fatal(app.Listen(":" + os.Getenv("APP_PORT")))
}
