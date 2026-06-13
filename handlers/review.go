package handlers

import (
	"net/http"
	"strconv"

	"food-delivery/review-service/db"
	"food-delivery/review-service/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateReview(c *gin.Context) {
	var review models.Review
	if err := c.ShouldBindJSON(&review); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if review.Rating < 1 || review.Rating > 5 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "rating must be between 1 and 5"})
		return
	}
	if err := db.DB.Create(&review).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "you have already reviewed this order"})
		return
	}
	updateRestaurantRating(review.RestaurantID)
	c.JSON(http.StatusCreated, review)
}

func GetRestaurantReviews(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 50 {
		limit = 10
	}
	offset := (page - 1) * limit

	var reviews []models.Review
	var total int64
	db.DB.Model(&models.Review{}).Where("restaurant_id = ?", id).Count(&total)
	db.DB.Where("restaurant_id = ?", id).Order("created_at desc").Offset(offset).Limit(limit).Find(&reviews)

	c.JSON(http.StatusOK, gin.H{
		"reviews": reviews,
		"total":   total,
		"page":    page,
		"limit":   limit,
		"pages":   (total + int64(limit) - 1) / int64(limit),
	})
}

func GetRestaurantRatingStats(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var stats models.RestaurantRating
	if err := db.DB.Where("restaurant_id = ?", id).First(&stats).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{"restaurant_id": id, "avg_rating": 0, "total_reviews": 0})
		return
	}
	c.JSON(http.StatusOK, stats)
}

func GetUserReviews(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit

	var reviews []models.Review
	var total int64
	db.DB.Model(&models.Review{}).Where("user_id = ?", id).Count(&total)
	db.DB.Where("user_id = ?", id).Order("created_at desc").Offset(offset).Limit(limit).Find(&reviews)
	c.JSON(http.StatusOK, gin.H{"reviews": reviews, "total": total})
}

func MarkHelpful(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	db.DB.Model(&models.Review{}).Where("id = ?", id).UpdateColumn("helpful_count", gorm.Expr("helpful_count + 1"))
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func updateRestaurantRating(restaurantID uint) {
	var results struct {
		Avg   float64
		Total int
		S1    int
		S2    int
		S3    int
		S4    int
		S5    int
	}
	db.DB.Raw(`
		SELECT
			AVG(rating) as avg,
			COUNT(*) as total,
			SUM(CASE WHEN rating=1 THEN 1 ELSE 0 END) as s1,
			SUM(CASE WHEN rating=2 THEN 1 ELSE 0 END) as s2,
			SUM(CASE WHEN rating=3 THEN 1 ELSE 0 END) as s3,
			SUM(CASE WHEN rating=4 THEN 1 ELSE 0 END) as s4,
			SUM(CASE WHEN rating=5 THEN 1 ELSE 0 END) as s5
		FROM reviews WHERE restaurant_id = ? AND deleted_at IS NULL
	`, restaurantID).Scan(&results)

	db.DB.Save(&models.RestaurantRating{
		RestaurantID: restaurantID,
		AvgRating:    results.Avg,
		TotalReviews: results.Total,
		Star1:        results.S1,
		Star2:        results.S2,
		Star3:        results.S3,
		Star4:        results.S4,
		Star5:        results.S5,
	})
}
