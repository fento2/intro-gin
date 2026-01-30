package config

import (
	"intro-gin/cmd/models"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dsn := os.Getenv("DATABASE_URL")
	// Example:
	// postgres://user:password@localhost:5432/dbname?sslmode=disable
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database")
	}
	if err := db.AutoMigrate(models.All...); err != nil {
		log.Fatal(err)
	}
	DB = db
	log.Println("Database connected")
}
