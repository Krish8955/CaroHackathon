package database

import (
	"carousell/models"
	"log"
	"os"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("app.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate the schema
	err = DB.AutoMigrate(
		&models.User{},
		&models.Listing{},
		&models.Like{},
		&models.Comment{},
		&models.View{},
		&models.Follow{},
		&models.Order{},
	)
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Create static directories if they don't exist
	os.MkdirAll("static/videos", 0755)
	os.MkdirAll("static/images", 0755)

	// Seed the database with sample data
	seedDatabase()
}

func seedDatabase() {
	// Check if we already have users
	var userCount int64
	DB.Model(&models.User{}).Count(&userCount)
	if userCount > 0 {
		return // Already seeded
	}

	// Create sample users
	seller1 := models.User{
		Name:         "John Seller",
		Email:        "john@example.com",
		PasswordHash: "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi", // password
		IsSeller:     true,
		Gender:       "male",
	}
	seller2 := models.User{
		Name:         "Jane Seller",
		Email:        "jane@example.com",
		PasswordHash: "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi", // password
		IsSeller:     true,
		Gender:       "female",
	}
	buyer1 := models.User{
		Name:         "Bob Buyer",
		Email:        "bob@example.com",
		PasswordHash: "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi", // password
		IsSeller:     false,
		Gender:       "male",
	}
	buyer2 := models.User{
		Name:         "Alice Buyer",
		Email:        "alice@example.com",
		PasswordHash: "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi", // password
		IsSeller:     false,
		Gender:       "female",
	}

	DB.Create(&seller1)
	DB.Create(&seller2)
	DB.Create(&buyer1)
	DB.Create(&buyer2)

	// Create sample listings
	listing1 := models.Listing{
		Name:        "Amazing Product 1",
		Description: "This is an amazing product that you'll love!",
		VideoURL:    "/static/videos/sample1.mp4",
		Images:      `["/static/images/sample1_1.jpg","/static/images/sample1_2.jpg"]`,
		CCID:        "CC001",
		Tags:        "electronics,gadgets,tech",
		SellerID:    seller1.ID,
		PriceCents:  2999, // $29.99
		StockQty:    10,
	}
	listing2 := models.Listing{
		Name:        "Fashion Item 2",
		Description: "Trendy fashion item for the modern person",
		VideoURL:    "/static/videos/sample2.mp4",
		Images:      `["/static/images/sample2_1.jpg"]`,
		CCID:        "CC002",
		Tags:        "fashion,clothing,style",
		SellerID:    seller2.ID,
		PriceCents:  4999, // $49.99
		StockQty:    5,
	}
	listing3 := models.Listing{
		Name:        "Home Decor 3",
		Description: "Beautiful home decoration piece",
		VideoURL:    "/static/videos/sample3.mp4",
		Images:      `["/static/images/sample3_1.jpg","/static/images/sample3_2.jpg","/static/images/sample3_3.jpg"]`,
		CCID:        "CC003",
		Tags:        "home,decor,interior",
		SellerID:    seller1.ID,
		PriceCents:  1999, // $19.99
		StockQty:    15,
	}

	DB.Create(&listing1)
	DB.Create(&listing2)
	DB.Create(&listing3)

	// Create sample likes
	like1 := models.Like{ListingID: listing1.ID, UserID: buyer1.ID}
	like2 := models.Like{ListingID: listing1.ID, UserID: buyer2.ID}
	like3 := models.Like{ListingID: listing2.ID, UserID: buyer1.ID}

	DB.Create(&like1)
	DB.Create(&like2)
	DB.Create(&like3)

	// Create sample comments
	comment1 := models.Comment{
		ListingID: listing1.ID,
		UserID:    buyer1.ID,
		Comment:   "This looks amazing! I want to buy it.",
	}
	comment2 := models.Comment{
		ListingID: listing2.ID,
		UserID:    buyer2.ID,
		Comment:   "Great quality and fast shipping!",
	}

	DB.Create(&comment1)
	DB.Create(&comment2)

	// Create sample views
	view1 := models.View{ListingID: listing1.ID, UserID: buyer1.ID, DurationMs: 15000, Completed: true}
	view2 := models.View{ListingID: listing1.ID, UserID: buyer2.ID, DurationMs: 8000, Completed: false}
	view3 := models.View{ListingID: listing2.ID, UserID: buyer1.ID, DurationMs: 12000, Completed: true}

	DB.Create(&view1)
	DB.Create(&view2)
	DB.Create(&view3)

	// Create sample follows
	follow1 := models.Follow{FollowerID: buyer1.ID, SellerID: seller1.ID}
	follow2 := models.Follow{FollowerID: buyer2.ID, SellerID: seller2.ID}

	DB.Create(&follow1)
	DB.Create(&follow2)

	log.Println("Database seeded successfully!")
} 