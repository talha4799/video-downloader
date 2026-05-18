package main

import (
	"log"
	"newly/cors"
	"newly/db"
	"newly/routes"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if exists
	godotenv.Load()

	// Initialize SQLite database (creates tables if not present)
	if _, err := db.Init(); err != nil {
		log.Fatalf("❌ Database init failed: %v", err)
	}

	// Set Gin mode
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize router
	router := gin.Default()

	// Increase multipart memory for image uploads (10 MB)
	router.MaxMultipartMemory = 10 << 20

	// Apply CORS middleware BEFORE routes
	router.Use(cors.New())

	// Setup routes
	routes.SetupRoutes(router)

	// Get port from env or default to 8081
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("🚀 Server starting on port %s", port)
	log.Printf("📁 Images stored in:  ./assets")
	log.Printf("🎬 Videos stored in:  ./videos")
	log.Printf("🗄️  Database at:       ./data/app.db")
	log.Printf("🌐 Image upload:      POST http://localhost:%s/api/v1/images/upload", port)
	log.Printf("🌐 Video download:    POST http://localhost:%s/api/v1/videos/download", port)
	log.Printf("🌐 Video info:        GET  http://localhost:%s/api/v1/videos/info?url=...", port)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
