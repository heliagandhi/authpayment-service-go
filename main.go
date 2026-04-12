// @title Auth Payment Service API
// @version 1.0
// @description API for Auth Payment System (Consumer, Merchant, Transaction)
// @host localhost:8080
// @BasePath /api/v1

// JWT Authorization
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

package main

import (
	"log"
	"os"

	"authpayment-service-go/config"
	"authpayment-service-go/routes"

	docs "authpayment-service-go/docs"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	// LOAD .env
	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found")
	}

	// Connect Database
	config.ConnectDB()

	baseURL := os.Getenv("BASE_URL")

	if baseURL == "" {
		baseURL = "localhost:8080"
	}

	docs.SwaggerInfo.Host = baseURL

	// Set scheme
	scheme := "http"
	if os.Getenv("RAILWAY_ENVIRONMENT") != "" {
		scheme = "https"
	}
	docs.SwaggerInfo.Schemes = []string{scheme}

	// Setup Gin Mode
	mode := os.Getenv("GIN_MODE")
	if mode == "" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(mode)
	}

	// Setup Router
	router := routes.SetupRouter()

	// Get PORT
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port:", port)

	if err = router.Run(":" + port); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
