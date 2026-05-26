package main

import (
	"log"
	"os"

	"dep-risk-scanner/handlers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
    // Load .env file — like dotenv in Node.js
    // The _ means "ignore the error" — if .env doesn't exist, that's fine
    _ = godotenv.Load()

    // Create the Gin router — like express() in Node
    r := gin.Default()

    // Enable CORS so Next.js (port 3000) can talk to Go (port 8080)
    r.Use(cors.New(cors.Config{
        AllowOrigins: []string{"http://localhost:3000"},
        AllowMethods: []string{"POST", "GET", "OPTIONS"},
        AllowHeaders: []string{"Content-Type"},
    }))

    // Register routes
    r.POST("/scan", handlers.Scan)

    // Health check — useful for Docker/deployment
    r.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "ok"})
    })

    // Read port from env or default to 8080
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    log.Printf("Backend running on http://localhost:%s", port)
    r.Run(":" + port) // like app.listen() in Express
}