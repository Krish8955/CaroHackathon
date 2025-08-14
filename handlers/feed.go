package handlers

import (
	"carousell/database"
	"carousell/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CommentRequest struct {
	Comment string `json:"comment" binding:"required"`
}

type BuyRequest struct {
	Quantity int `json:"quantity" binding:"required,min=1"`
}

func GetRecommendedFeed(c *gin.Context) {
	query := c.Query("q")
	gender := c.Query("gender")

	var listings []models.Listing
	db := database.DB.Preload("Seller")

	// Apply search filter if query provided
	if query != "" {
		db = db.Where("name LIKE ? OR description LIKE ? OR tags LIKE ?",
			"%"+query+"%", "%"+query+"%", "%"+query+"%")
	}

	// Apply gender filter if provided
	if gender != "" {
		db = db.Joins("JOIN users ON users.id = listings.seller_id").
			Where("users.gender = ?", gender)
	}

	// Get listings ordered by creation date (newest first)
	if err := db.Order("listings.created_at DESC").Find(&listings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch listings"})
		return
	}

	// For each listing, get additional data
	var result []gin.H
	for _, listing := range listings {
		// Get likes count
		var likesCount int64
		database.DB.Model(&models.Like{}).Where("listing_id = ?", listing.ID).Count(&likesCount)

		// Get comments count
		var commentsCount int64
		database.DB.Model(&models.Comment{}).Where("listing_id = ?", listing.ID).Count(&commentsCount)

		// Check if current user liked this listing
		var isLiked bool
		if userID, exists := c.Get("user_id"); exists {
			var likeCount int64
			database.DB.Model(&models.Like{}).Where("listing_id = ? AND user_id = ?", listing.ID, userID).Count(&likeCount)
			isLiked = likeCount > 0
		}

		result = append(result, gin.H{
			"id":             listing.ID,
			"name":           listing.Name,
			"description":    listing.Description,
			"video_url":      listing.VideoURL,
			"images":         listing.Images,
			"ccid":           listing.CCID,
			"tags":           listing.Tags,
			"price_cents":    listing.PriceCents,
			"stock_qty":      listing.StockQty,
			"created_at":     listing.CreatedAt,
			"seller":         listing.Seller,
			"likes_count":    likesCount,
			"comments_count": commentsCount,
			"is_liked":       isLiked,
		})
	}

	c.JSON(http.StatusOK, result)
}

func LikeListing(c *gin.Context) {
	listingID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid listing ID"})
		return
	}

	userID := c.GetUint("user_id")

	// Check if already liked
	var existingLike models.Like
	if err := database.DB.Where("listing_id = ? AND user_id = ?", listingID, userID).First(&existingLike).Error; err == nil {
		// Unlike
		database.DB.Delete(&existingLike)
		c.JSON(http.StatusOK, gin.H{"message": "Unliked", "liked": false})
		return
	}

	// Like
	like := models.Like{
		ListingID: uint(listingID),
		UserID:    userID,
	}

	if err := database.DB.Create(&like).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to like listing"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Liked", "liked": true})
}

func CommentOnListing(c *gin.Context) {
	listingID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid listing ID"})
		return
	}

	var req CommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("user_id")

	comment := models.Comment{
		ListingID: uint(listingID),
		UserID:    userID,
		Comment:   req.Comment,
	}

	if err := database.DB.Create(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create comment"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Comment created successfully",
		"comment": comment,
	})
}

func ViewListing(c *gin.Context) {
	listingID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid listing ID"})
		return
	}

	userID := c.GetUint("user_id")

	// Check if view already exists for this user and listing
	var existingView models.View
	if err := database.DB.Where("listing_id = ? AND user_id = ?", listingID, userID).First(&existingView).Error; err == nil {
		// Update existing view
		existingView.DurationMs += 5000       // Add 5 seconds for this view
		if existingView.DurationMs >= 15000 { // Mark as completed if watched for 15+ seconds
			existingView.Completed = true
		}
		database.DB.Save(&existingView)
	} else {
		// Create new view
		view := models.View{
			ListingID:  uint(listingID),
			UserID:     userID,
			DurationMs: 5000, // Initial 5 seconds
			Completed:  false,
		}
		database.DB.Create(&view)
	}

	c.JSON(http.StatusOK, gin.H{"message": "View recorded"})
}

func BuyListing(c *gin.Context) {
	listingID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid listing ID"})
		return
	}

	var req BuyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("user_id")

	// Get listing
	var listing models.Listing
	if err := database.DB.First(&listing, listingID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Listing not found"})
		return
	}

	// Check stock
	if listing.StockQty < req.Quantity {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient stock"})
		return
	}

	// Calculate total price
	totalPriceCents := listing.PriceCents * req.Quantity

	// Create order
	order := models.Order{
		BuyerID:         userID,
		ListingID:       uint(listingID),
		Quantity:        req.Quantity,
		TotalPriceCents: totalPriceCents,
	}

	if err := database.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}

	// Update stock
	listing.StockQty -= req.Quantity
	database.DB.Save(&listing)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Order created successfully",
		"order":   order,
	})
}

func FollowSeller(c *gin.Context) {
	sellerID, err := strconv.ParseUint(c.Param("seller_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid seller ID"})
		return
	}

	userID := c.GetUint("user_id")

	// Check if already following
	var existingFollow models.Follow
	if err := database.DB.Where("follower_id = ? AND seller_id = ?", userID, sellerID).First(&existingFollow).Error; err == nil {
		// Unfollow
		database.DB.Delete(&existingFollow)
		c.JSON(http.StatusOK, gin.H{"message": "Unfollowed", "following": false})
		return
	}

	// Follow
	follow := models.Follow{
		FollowerID: userID,
		SellerID:   uint(sellerID),
	}

	if err := database.DB.Create(&follow).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to follow seller"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Followed", "following": true})
}

func ShareListing(c *gin.Context) {
	// This is a placeholder for share functionality
	// In a real app, this would integrate with social media APIs
	c.JSON(http.StatusOK, gin.H{"message": "Share functionality would be implemented here"})
}
