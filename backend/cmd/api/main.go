package main

import (
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	api "flashnews-api/internal/api"
	"flashnews-api/internal/pkg/scheduler"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	app := fiber.New(fiber.Config{
		BodyLimit: 500 * 1024 * 1024, // 500MB — untuk upload video sosmed
	})

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	// Setup API routes
	api.SetupRoutes(app)

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Serve frontend static build if available (production mode)
	// In dev mode, Vite dev server handles frontend separately
	frontendDist := filepath.Join("..", "frontend", "dist")
	if _, err := os.Stat(frontendDist); err == nil {
		log.Printf("📦 Serving frontend from %s", frontendDist)
		app.Static("/", frontendDist)
		// SPA fallback: serve index.html for non-API, non-file routes
		app.Get("/*", func(c *fiber.Ctx) error {
			return c.SendFile(filepath.Join(frontendDist, "index.html"))
		})
	} else {
		log.Println("🔧 Dev mode: frontend via Vite dev server (npm run dev)")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Menjalankan server di goroutine yang terpisah
	go func() {
		if err := app.Listen(":" + port); err != nil {
			log.Fatalf("Error starting server: %v", err)
		}
	}()

	log.Printf("✅ Backend is RUNNING on http://localhost:%s", port)
	log.Println("🛑 Press CTRL+C to stop the backend server")

	// Start auto-publish scheduler
	sched := scheduler.GetInstance()
	sched.Start()

	// Menunggu signal interrupt (Ctrl+C)
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	<-c // Blokir sampai signal diterima
	log.Println("Gracefully shutting down backend...")

	// Stop scheduler
	sched.Stop()

	if err := app.Shutdown(); err != nil {
		log.Printf("Error shutting down: %v", err)
	}
	log.Println("Backend stopped successfully.")
}
