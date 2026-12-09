package main

import (
	"log"

	"inventory_management/config"
	"inventory_management/handlers"
	"inventory_management/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found; using system environment variables")
	}

	db, err := config.ConnectDatabase()
	if err != nil {
		log.Fatal(err)
	}

	if err := config.SeedDatabase(db); err != nil {
		log.Fatal(err)
	}

	inventoryHandler := handlers.NewInventoryHandler(db)

	router := gin.Default()

	routes.SetupRoutes(router, inventoryHandler)

	log.Println("Starting inventory API on port 8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
