package models

import "gorm.io/gorm"

type Review struct {
	gorm.Model
	UserID         uint   `json:"user_id" gorm:"not null;index"`
	RestaurantID   uint   `json:"restaurant_id" gorm:"not null;index"`
	OrderID        uint   `json:"order_id" gorm:"uniqueIndex"`
	Rating         int    `json:"rating" gorm:"not null;check:rating >= 1 AND rating <= 5"`
	FoodRating     int    `json:"food_rating"`
	DeliveryRating int    `json:"delivery_rating"`
	Comment        string `json:"comment"`
	IsVerified     bool   `json:"is_verified" gorm:"default:false"`
	HelpfulCount   int    `json:"helpful_count"`
}

type RestaurantRating struct {
	gorm.Model
	RestaurantID uint    `json:"restaurant_id" gorm:"uniqueIndex"`
	AvgRating    float64 `json:"avg_rating"`
	TotalReviews int     `json:"total_reviews"`
	Star1        int     `json:"star_1"`
	Star2        int     `json:"star_2"`
	Star3        int     `json:"star_3"`
	Star4        int     `json:"star_4"`
	Star5        int     `json:"star_5"`
}
