package handlers

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	MaxVideoSize = 20 * 1024 * 1024 // 20MB
	MaxImageSize = 5 * 1024 * 1024  // 5MB
)

func UploadVideo(c *gin.Context) {
	file, err := c.FormFile("video")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No video file provided"})
		return
	}

	// Validate file size
	if file.Size > MaxVideoSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Video file too large. Maximum size is 20MB"})
		return
	}

	// Validate file type
	if !isValidVideoFile(file) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid video file type. Supported: mp4, avi, mov, wmv"})
		return
	}

	// Generate unique filename
	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	filepath := fmt.Sprintf("static/videos/%s", filename)

	// Save file
	if err := c.SaveUploadedFile(file, filepath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save video file"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Video uploaded successfully",
		"video_url": "/" + filepath,
		"filename":  filename,
	})
}

func UploadImage(c *gin.Context) {
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No image file provided"})
		return
	}

	// Validate file size
	if file.Size > MaxImageSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Image file too large. Maximum size is 5MB"})
		return
	}

	// Validate file type
	if !isValidImageFile(file) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid image file type. Supported: jpg, jpeg, png, gif"})
		return
	}

	// Generate unique filename
	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	filepath := fmt.Sprintf("static/images/%s", filename)

	// Save file
	if err := c.SaveUploadedFile(file, filepath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save image file"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Image uploaded successfully",
		"image_url": "/" + filepath,
		"filename":  filename,
	})
}

func isValidVideoFile(file *multipart.FileHeader) bool {
	allowedTypes := []string{".mp4", ".avi", ".mov", ".wmv", ".flv", ".webm"}
	ext := strings.ToLower(filepath.Ext(file.Filename))

	for _, allowedType := range allowedTypes {
		if ext == allowedType {
			return true
		}
	}
	return false
}

func isValidImageFile(file *multipart.FileHeader) bool {
	allowedTypes := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp"}
	ext := strings.ToLower(filepath.Ext(file.Filename))

	for _, allowedType := range allowedTypes {
		if ext == allowedType {
			return true
		}
	}
	return false
}
