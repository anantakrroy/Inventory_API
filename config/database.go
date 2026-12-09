package config

import (
	"errors"
	"fmt"
	"log"
	"os"

	"inventory_management/models"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDatabase() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")

	if dsn == "" {
		return nil, errors.New("DATABASE_URL environment variable is not set")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	err = db.AutoMigrate(&models.Item{})
	if err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Println("Database connected and migration completed")

	return db, nil
}

func SeedDatabase(db *gorm.DB) error {
	var count int64

	if err := db.Model(&models.Item{}).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		log.Println("Database already contains inventory items; skipping seed")
		return nil
	}

	items := []models.Item{
		{ID: uuid.New().String(), Name: "Laptop", Stock: 10, Price: 999.99},
		{ID: uuid.New().String(), Name: "Keyboard", Stock: 25, Price: 49.99},
		{ID: uuid.New().String(), Name: "Mouse", Stock: 40, Price: 19.99},
		{ID: uuid.New().String(), Name: "Monitor", Stock: 15, Price: 249.99},
		{ID: uuid.New().String(), Name: "Webcam", Stock: 20, Price: 79.99},
	}

	if err := db.Create(&items).Error; err != nil {
		return fmt.Errorf("failed to seed database: %w", err)
	}

	log.Println("Sample inventory items seeded successfully")
	return nil
}
