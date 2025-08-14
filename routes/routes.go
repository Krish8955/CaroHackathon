package routes

import (
	"carousell/handlers"
	"carousell/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()

	// Serve static files
	r.Static("/static", "./static")

	// HTML pages
	r.LoadHTMLGlob("templates/*")
	
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "feed.html", gin.H{
			"title": "Video Commerce Feed",
		})
	})

	r.GET("/upload", func(c *gin.Context) {
		c.HTML(http.StatusOK, "upload.html", gin.H{
			"title": "Upload Product",
		})
	})

	// Auth routes (no middleware)
	auth := r.Group("/auth")
	{
		auth.POST("/signup", handlers.Signup)
		auth.POST("/login", handlers.Login)
	}

	// Protected routes
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		// Seller routes
		seller := protected.Group("/")
		seller.Use(middleware.SellerOnly())
		{
			seller.POST("/ldp", handlers.CreateListing)
			seller.GET("/ldp/:id/metrics", handlers.GetListingMetrics)
		}

		// Buyer routes
		buyer := protected.Group("/")
		{
			buyer.GET("/feed/recommended", handlers.GetRecommendedFeed)
			buyer.POST("/carousel/:id/like", handlers.LikeListing)
			buyer.POST("/carousel/:id/comment", handlers.CommentOnListing)
			buyer.POST("/carousel/:id/view", handlers.ViewListing)
			buyer.POST("/buy/:id", handlers.BuyListing)
			buyer.POST("/follow/:seller_id", handlers.FollowSeller)
			buyer.POST("/share", handlers.ShareListing)
		}
	}

	// Upload routes (no auth required for demo, but should be protected in production)
	upload := r.Group("/upload")
	{
		upload.POST("/video", handlers.UploadVideo)
		upload.POST("/image", handlers.UploadImage)
	}

	return r
} 