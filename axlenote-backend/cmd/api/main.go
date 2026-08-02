package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/axlenote/axlenote-backend/internal/handlers"
	"github.com/axlenote/axlenote-backend/internal/notification"
	"github.com/axlenote/axlenote-backend/internal/repository"
	"github.com/axlenote/axlenote-backend/internal/scheduler"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	_ "github.com/lib/pq"
)

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	// Database Connection
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_USER", "axleuser"),
		getEnv("DB_PASSWORD", "axlepass"),
		getEnv("DB_NAME", "axlenote"),
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	// Wait for the database to become ready (e.g. postgres still booting)
	for i := 1; ; i++ {
		if err := db.Ping(); err == nil {
			break
		} else if i < 15 {
			log.Printf("Warning: Database not ready (attempt %d/15): %v", i, err)
			time.Sleep(2 * time.Second)
		} else {
			log.Fatalf("Database unreachable after %d attempts: %v", i, err)
		}
	}
	log.Println("Connected to Database")

	// Simple Migration Runner
	migrationFiles := []string{
		"db/migrations/001_initial_schema.sql",
		"db/migrations/002_expanded_schema.sql",
		"db/migrations/003_ensure_schema_columns.sql",
		"db/migrations/004_documents_and_reminders.sql",
		"db/migrations/005_reminder_notification.sql",
		"db/migrations/006_document_tags.sql",
	}

	for _, file := range migrationFiles {
		schema, err := os.ReadFile(file)
		if err != nil {
			log.Fatalf("Fatal: Could not read migration file %s: %v", file, err)
		}
		_, err = db.Exec(string(schema))
		if err != nil {
			log.Fatalf("Fatal: Failed to apply migration %s: %v", file, err)
		}
		log.Printf("Migration %s applied successfully", file)
	}

	queries := repository.New(db)
	h := handlers.New(queries, db)

	// Notification & Scheduler
	notifier := notification.New()
	sched := scheduler.New(db, queries, notifier)
	sched.Start()

	app := fiber.New()

	// Middleware
	app.Use(logger.New(logger.Config{
		Next: func(c *fiber.Ctx) bool {
			return c.Path() == "/health"
		},
	}))
	corsOrigin := getEnv("CORS_ORIGIN", "http://localhost:5173,http://localhost:3000")
	app.Use(cors.New(cors.Config{
		AllowOrigins: corsOrigin,
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Content-Type,Authorization",
	}))

	// Auth Middleware
	app.Use(handlers.AuthMiddleware())

	// Routes
	app.Get("/health", h.HealthCheck)

	// API Group
	api := app.Group("/api/v1")
	api.Post("/login", h.Login)
	api.Get("/vehicles", h.GetVehicles)
	api.Post("/vehicles", h.CreateVehicle)
	api.Put("/vehicles/:id", h.UpdateVehicle)
	api.Get("/vehicles/:id", h.GetVehicle)
	api.Delete("/vehicles/:id", h.DeleteVehicle)

	api.Get("/vehicles/:vehicleId/services", h.ListServiceRecords)
	api.Post("/services", h.CreateServiceRecord)
	api.Put("/services/:id", h.UpdateServiceRecord)
	api.Delete("/services/:id", h.DeleteServiceRecord)

	api.Get("/vehicles/:vehicleId/fuel", h.ListFuelLogs)
	api.Post("/fuel", h.CreateFuelLog)
	api.Put("/fuel/:id", h.UpdateFuelLog)
	api.Delete("/fuel/:id", h.DeleteFuelLog)

	api.Get("/vehicles/:vehicleId/reminders", h.ListReminders)
	api.Get("/reminders/upcoming", h.ListUpcomingReminders)
	api.Post("/reminders", h.CreateReminder)
	api.Put("/reminders/:id", h.UpdateReminder)
	api.Put("/reminders/:id/complete", h.CompleteReminder)
	api.Delete("/reminders/:id", h.DeleteReminder)

	api.Get("/vehicles/:id/stats", h.GetVehicleStats)
	api.Get("/fleet/stats", h.GetFleetStats)

	api.Get("/vehicles/:vehicleId/documents", h.ListDocuments)
	api.Post("/documents", h.CreateDocument)
	api.Delete("/documents/:id", h.DeleteDocument)

	api.Get("/config", h.GetConfig)

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("Shutting down...")

		sched.Stop()

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := app.ShutdownWithContext(ctx); err != nil {
			log.Printf("Error during shutdown: %v", err)
		}
		db.Close()
	}()

	log.Fatal(app.Listen(":3000"))
}
