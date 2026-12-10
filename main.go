// @title Inventory Management API
// @version 1.0
// @description REST API for managing inventory items.
// @description Supports creating, retrieving, updating, deleting, filtering and sorting inventory.
// @host localhost:8080
// @BasePath /
// @schemes http

package main

import (
	"log"

	"inventory_management/config"
	"inventory_management/handlers"
	"inventory_management/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/swaggo/files"
	"github.com/swaggo/gin-swagger"
	"inventory_management/docs"
)

func main() {
	// Throw error if no environment variables found
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found; using system environment variables")
	}

	// Confugure swagger
	docs.SwaggerInfo.Host = "localhost:8080"
	docs.SwaggerInfo.BasePath = "/"
	docs.SwaggerInfo.Schemes = []string{"http"}

	db, err := config.ConnectDatabase()
	if err != nil {
		log.Fatal(err)
	}

	if err := config.SeedDatabase(db); err != nil {
		log.Fatal(err)
	}

	inventoryHandler := handlers.NewInventoryHandler(db)

	router := gin.Default()

	// swagger endpoint
	router.GET("/swagger/*any",
		ginSwagger.WrapHandler(swaggerFiles.Handler),
	)

	routes.SetupRoutes(router, inventoryHandler)

	log.Println("Starting inventory API on port 8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
