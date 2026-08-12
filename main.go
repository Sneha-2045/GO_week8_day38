package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"blog-api/config"
	"blog-api/models"
	"blog-api/routes"
)

func main() {

	// Load environment variables
	err := godotenv.Load()

	if err != nil {
		log.Println(".env file not found. Using system environment variables.")
	}

	// Connect to PostgreSQL
	config.ConnectDatabase()

	// Automatically create/update tables
	err = config.DB.AutoMigrate(&models.Blog)

	if err != nil {
		log.Fatal("Database migration failed:", err)
	}

	log.Println("Database migration completed.")

	// Create Gin router
	router := gin.Default()

	// Health check
	router.GET("/", func(c *gin.Context) {

		c.JSON(200, gin.H{
			"message": "Blog API is running",
			"status":  "success",
		})
	})

	// API health check
	router.GET("/health", func(c *gin.Context) {

		c.JSON(200, gin.H{
			"status": "healthy",
		})
	})

	// Blog routes
	routes.BlogRoutes(router)

	// Port
	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port:", port)

	// Start server
	err = router.Run(":" + port)

	if err != nil {
		log.Fatal("Failed to start server:", err)
	}
}