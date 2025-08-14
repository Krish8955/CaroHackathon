package models

import (
	"time"
)

type User struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Name         string    `json:"name" gorm:"not null"`
	Email        string    `json:"email" gorm:"unique;not null"`
	PasswordHash string    `json:"-" gorm:"not null"`
	IsSeller     bool      `json:"is_seller" gorm:"default:false"`
	Gender       string    `json:"gender"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Listing struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"not null"`
	Description string    `json:"description"`
	VideoURL    string    `json:"video_url" gorm:"not null"`
	Images      string    `json:"images"` // JSON array as string
	CCID        string    `json:"ccid"`
	Tags        string    `json:"tags"` // comma separated
	SellerID    uint      `json:"seller_id" gorm:"not null"`
	PriceCents  int       `json:"price_cents" gorm:"not null"`
	StockQty    int       `json:"stock_qty" gorm:"not null"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Seller      User      `json:"seller" gorm:"foreignKey:SellerID"`
}

type Like struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	ListingID uint      `json:"listing_id" gorm:"not null"`
	UserID    uint      `json:"user_id" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	Listing   Listing   `json:"listing" gorm:"foreignKey:ListingID"`
	User      User      `json:"user" gorm:"foreignKey:UserID"`
}

type Comment struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	ListingID       uint      `json:"listing_id" gorm:"not null"`
	ParentCommentID *uint     `json:"parent_comment_id"`
	UserID          uint      `json:"user_id" gorm:"not null"`
	Comment         string    `json:"comment" gorm:"not null"`
	Likes           int       `json:"likes" gorm:"default:0"`
	CreatedAt       time.Time `json:"created_at"`
	Listing         Listing   `json:"listing" gorm:"foreignKey:ListingID"`
	User            User      `json:"user" gorm:"foreignKey:UserID"`
}

type View struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	ListingID  uint      `json:"listing_id" gorm:"not null"`
	UserID     uint      `json:"user_id" gorm:"not null"`
	DurationMs int       `json:"duration_ms"`
	Completed  bool      `json:"completed" gorm:"default:false"`
	CreatedAt  time.Time `json:"created_at"`
	Listing    Listing   `json:"listing" gorm:"foreignKey:ListingID"`
	User       User      `json:"user" gorm:"foreignKey:UserID"`
}

type Follow struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	FollowerID uint      `json:"follower_id" gorm:"not null"`
	SellerID   uint      `json:"seller_id" gorm:"not null"`
	CreatedAt  time.Time `json:"created_at"`
	Follower   User      `json:"follower" gorm:"foreignKey:FollowerID"`
	Seller     User      `json:"seller" gorm:"foreignKey:SellerID"`
}

type Order struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	BuyerID         uint      `json:"buyer_id" gorm:"not null"`
	ListingID       uint      `json:"listing_id" gorm:"not null"`
	Quantity        int       `json:"quantity" gorm:"not null"`
	TotalPriceCents int       `json:"total_price_cents" gorm:"not null"`
	CreatedAt       time.Time `json:"created_at"`
	Buyer           User      `json:"buyer" gorm:"foreignKey:BuyerID"`
	Listing         Listing   `json:"listing" gorm:"foreignKey:ListingID"`
}

type ListingMetrics struct {
	ViewsCount     int     `json:"views_count"`
	LikesCount     int     `json:"likes_count"`
	CommentsCount  int     `json:"comments_count"`
	AvgWatchTime   float64 `json:"avg_watch_time"`
	CompletionRate float64 `json:"completion_rate"`
}
