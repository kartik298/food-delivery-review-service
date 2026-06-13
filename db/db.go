package db

import (
	"log"
	"os"

	"food-delivery/review-service/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Init() {
	dsn := os.Getenv("DB_DSN")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect db:", err)
	}
	db.AutoMigrate(&models.Review{}, &models.RestaurantRating{})
	DB = db
}
