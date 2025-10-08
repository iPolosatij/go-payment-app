package main

import (
	"log"
	"os"

	"go-payment-app/internal/database"
	"go-payment-app/internal/handlers"
	"go-payment-app/internal/robokassa"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	if err := database.InitDB(); err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}

	robokassaClient := robokassa.NewRobokassaClient()

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	{
		// Users routes
		api.POST("/users", handlers.CreateUser(database.DB))
		api.GET("/users/:id", handlers.GetUser(database.DB))

		// Contractors routes
		api.POST("/contractors", handlers.CreateContractor(database.DB))
		api.GET("/contractors/:id", handlers.GetContractor(database.DB))

		// Services routes
		api.POST("/services", handlers.CreateService(database.DB))
		api.GET("/services/:id", handlers.GetService(database.DB))

		// Client Services routes
		api.POST("/client-services", handlers.CreateClientService(database.DB))
		api.GET("/client-services/:id", handlers.GetClientService(database.DB))

		// Payments routes
		api.POST("/payments", handlers.CreatePayment(database.DB, robokassaClient))
		api.GET("/payments/:id", handlers.GetPayment(database.DB))
		api.POST("/payments/robokassa/initiate", handlers.InitiateRobokassaPayment(database.DB, robokassaClient))
		api.POST("/payments/robokassa/result", handlers.RobokassaResultHandler(database.DB, robokassaClient))
		api.GET("/payments/robokassa/success", handlers.RobokassaSuccessHandler(database.DB, robokassaClient))
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
