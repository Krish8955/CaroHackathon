package handlers

import (
	"carousell/database"
	"carousell/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CreateListingRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	VideoURL    string `json:"video_url" binding:"required"`
	Images      string `json:"images"`
	CCID        string `json:"ccid"`
	Tags        string `json:"tags"`
	PriceCents  int    `json:"price_cents" binding:"required"`
	StockQty    int    `json:"stock_qty" binding:"required"`
}

func CreateListing(c *gin.Context) {
	var req CreateListingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("user_id")

	listing := models.Listing{
		Name:        req.Name,
		Description: req.Description,
		VideoURL:    req.VideoURL,
		Images:      req.Images,
		CCID:        req.CCID,
		Tags:        req.Tags,
		SellerID:    userID,
		PriceCents:  req.PriceCents,
		StockQty:    req.StockQty,
	}

	if err := database.DB.Create(&listing).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create listing"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Listing created successfully",
		"listing": listing,
	})
}

func GetListingMetrics(c *gin.Context) {
	listingID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid listing ID"})
		return
	}

	userID := c.GetUint("user_id")

	// Check if the listing belongs to the authenticated seller
	var listing models.Listing
	if err := database.DB.Where("id = ? AND seller_id = ?", listingID, userID).First(&listing).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Listing not found or access denied"})
		return
	}

	// Get views count
	var viewsCount int64
	database.DB.Model(&models.View{}).Where("listing_id = ?", listingID).Count(&viewsCount)

	// Get likes count
	var likesCount int64
	database.DB.Model(&models.Like{}).Where("listing_id = ?", listingID).Count(&likesCount)

	// Get comments count
	var commentsCount int64
	database.DB.Model(&models.Comment{}).Where("listing_id = ?", listingID).Count(&commentsCount)

	// Get average watch time and completion rate
	var avgWatchTime float64
	var completionRate float64
	var totalDuration int64
	var completedViews int64

	database.DB.Model(&models.View{}).Where("listing_id = ?", listingID).Select("COALESCE(AVG(duration_ms), 0)").Scan(&avgWatchTime)
	database.DB.Model(&models.View{}).Where("listing_id = ?", listingID).Select("SUM(duration_ms)").Scan(&totalDuration)
	database.DB.Model(&models.View{}).Where("listing_id = ? AND completed = ?", listingID, true).Count(&completedViews)

	if viewsCount > 0 {
		completionRate = float64(completedViews) / float64(viewsCount) * 100
	}

	metrics := models.ListingMetrics{
		ViewsCount:     int(viewsCount),
		LikesCount:     int(likesCount),
		CommentsCount:  int(commentsCount),
		AvgWatchTime:   avgWatchTime,
		CompletionRate: completionRate,
	}

	c.JSON(http.StatusOK, metrics)
} 