package main

import (
	"net/http"
	"os"

	"food-delivery/review-service/db"
	"food-delivery/review-service/handlers"
	"github.com/gin-gonic/gin"
)

func main() {
	db.Init()

	r := gin.Default()
	r.POST("/reviews", handlers.CreateReview)
	r.GET("/reviews/restaurant/:id", handlers.GetRestaurantReviews)
	r.GET("/reviews/restaurant/:id/stats", handlers.GetRestaurantRatingStats)
	r.GET("/reviews/user/:id", handlers.GetUserReviews)
	r.POST("/reviews/:id/helpful", handlers.MarkHelpful)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "review-service"})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8088"
	}
	r.Run(":" + port)
}
