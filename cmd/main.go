package main

import (
	"fmt"
	"log"
	"log/slog"
	"nhims/internal/auth"
	"nhims/internal/middleware"
	"nhims/internal/patient"
	"nhims/pkg/redisstore"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

func main() {
	godotenv.Load()
	// ── Structured JSON Logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	// ── Database Connection

	dsn := fmt.Sprintf("sqlserver://%s:%s@%s:%s?database=%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_SERVER"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	db, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{})
	if err != nil {

		slog.Error("DB connection failed", slog.String("error", err.Error()))

		log.Fatal(err)

	}

	// ── Connection Pool

	sqlDB, err := db.DB()

	if err != nil {

		slog.Error("Failed to get sqlDB", slog.String("error", err.Error()))

		log.Fatal(err)

	}

	sqlDB.SetMaxIdleConns(10)

	sqlDB.SetMaxOpenConns(100)

	sqlDB.SetConnMaxLifetime(time.Hour)

	slog.Info("SQL Server connected with connection pool")

	// ── Redis

	if err := redisstore.Init(); err != nil {

		slog.Error("Redis connection failed", slog.String("error", err.Error()))

		log.Fatal(err)

	}

	slog.Info("Redis connected")

	// ── Fiber App

	app := fiber.New()
	app.Use(recover.New())
	app.Use(cors.New())
	app.Use(middleware.RateLimit(100, time.Minute))

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "nhims": "running"})
	})

	public := app.Group("/api/v1")
	auth.RegisterRoutes(public, db)
	patient.RegisterRoutes(public, db)

	// ── Graceful Shutdown

	go func() {

		slog.Info("NHIMS API running", slog.String("url", "http://localhost:"+os.Getenv("APP_PORT")))

		if err := app.Listen(":" + os.Getenv("APP_PORT")); err != nil {

			slog.Error("Server error", slog.String("error", err.Error()))

		}

	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit

	slog.Info("Gracefully shutting down...")

	_ = app.Shutdown()

	slog.Info("Server stopped")

}
