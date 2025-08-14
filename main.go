package main

import (
	"carousell/database"
	"carousell/routes"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// Set Gin to release mode for production
	gin.SetMode(gin.ReleaseMode)

	// Initialize database
	database.InitDB()

	// Setup routes
	r := routes.SetupRoutes()

	// Add CORS middleware for development
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Starting Carousell Video Commerce App on port %s", port)
	log.Printf("📱 Buyer Feed: http://localhost:%s/", port)
	log.Printf("📹 Seller Upload: http://localhost:%s/upload", port)
	log.Printf("🔧 API Documentation:")
	log.Printf("   - POST /auth/signup - Create user account")
	log.Printf("   - POST /auth/login - Login user")
	log.Printf("   - GET /feed/recommended - Get recommended videos")
	log.Printf("   - POST /carousel/:id/like - Like/unlike video")
	log.Printf("   - POST /carousel/:id/comment - Comment on video")
	log.Printf("   - POST /carousel/:id/view - Record video view")
	log.Printf("   - POST /buy/:id - Buy product")
	log.Printf("   - POST /follow/:seller_id - Follow seller")
	log.Printf("   - POST /upload/video - Upload video file")
	log.Printf("   - POST /upload/image - Upload image file")
	log.Printf("   - POST /ldp - Create listing (seller only)")
	log.Printf("   - GET /ldp/:id/metrics - Get listing metrics (seller only)")

	// Start server
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
