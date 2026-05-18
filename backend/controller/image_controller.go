package controllers

import (
	"fmt"
	"io"
	"net/http"
	"newly/models"
	"newly/services"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ImageController struct {
	imageService *services.ImageService
	assetsPath   string
}

func NewImageController() *ImageController {
	// Ensure assets directory exists
	assetsPath := "./assets"
	if err := os.MkdirAll(assetsPath, os.ModePerm); err != nil {
		panic(fmt.Sprintf("Failed to create assets directory: %v", err))
	}

	return &ImageController{
		imageService: services.NewImageService(),
		assetsPath:   assetsPath,
	}
}

// UploadImage handles image upload via file or URL
func (ic *ImageController) UploadImage(c *gin.Context) {
	var req models.UploadImageRequest

	// Bind form data
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ImageResponse{
			Success: false,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	// Validate image type (now accepts any non-empty string)
	if !isValidImageType(req.Type) {
		c.JSON(http.StatusBadRequest, models.ImageResponse{
			Success: false,
			Message: "Invalid image type. Type must be a non-empty string (e.g., menu, profile, banner, custom_type, etc.)",
		})
		return
	}

	var fileData []byte
	var mimeType string
	var fileSize int64
	var source string

	// Check if URL is provided (fetch from external source)
	if req.URL != "" {
		// Download image from URL
		data, _, mime, size, err := ic.fetchImageFromURL(req.URL)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ImageResponse{
				Success: false,
				Message: "Failed to fetch image from URL: " + err.Error(),
			})
			return
		}
		fileData = data
		mimeType = mime
		fileSize = size
		source = "url"
	} else {
		// Handle file upload
		file, header, err := c.Request.FormFile("image")
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ImageResponse{
				Success: false,
				Message: "No image file provided. Use 'image' field for file upload or 'url' param for external image.",
			})
			return
		}
		defer file.Close()

		// Validate file size (max 5MB)
		const maxSize = 5 * 1024 * 1024 // 5MB
		if header.Size > maxSize {
			c.JSON(http.StatusBadRequest, models.ImageResponse{
				Success: false,
				Message: fmt.Sprintf("File too large. Maximum size is 5MB, got %.2fMB", float64(header.Size)/(1024*1024)),
			})
			return
		}

		// Validate MIME type (JPG/PNG only)
		mimeType = header.Header.Get("Content-Type")
		if !isValidMimeType(mimeType) {
			c.JSON(http.StatusBadRequest, models.ImageResponse{
				Success: false,
				Message: "Invalid file type. Only JPG and PNG are allowed. Got: " + mimeType,
			})
			return
		}

		// Read file data
		data, err := io.ReadAll(file)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ImageResponse{
				Success: false,
				Message: "Failed to read file: " + err.Error(),
			})
			return
		}

		fileData = data
		fileSize = header.Size
		source = "upload"
	}

	// Validate file data is not empty
	if len(fileData) == 0 {
		c.JSON(http.StatusBadRequest, models.ImageResponse{
			Success: false,
			Message: "Empty image data received",
		})
		return
	}

	// Generate unique filename
	ext := getExtensionFromMimeType(mimeType)
	uniqueFileName := fmt.Sprintf("%s_%s_%s%s", req.Type, req.ID, uuid.New().String()[:8], ext)
	filePath := filepath.Join(ic.assetsPath, uniqueFileName)

	// Save file to assets folder
	if err := os.WriteFile(filePath, fileData, 0644); err != nil {
		c.JSON(http.StatusInternalServerError, models.ImageResponse{
			Success: false,
			Message: "Failed to save image: " + err.Error(),
		})
		return
	}

	// Generate URL for the saved image
	// In production, use your CDN or base URL
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = fmt.Sprintf("http://%s", c.Request.Host)
	}
	imageURL := fmt.Sprintf("%s/assets/%s", baseURL, uniqueFileName)

	// Create image model
	image := &models.Image{
		ID:        req.ID,
		Type:      req.Type,
		URL:       imageURL,
		FileName:  uniqueFileName,
		FileSize:  fileSize,
		MimeType:  mimeType,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Save to database (optional - depends on your DB setup)
	if err := ic.imageService.SaveImage(image); err != nil {
		// Clean up file if DB save fails
		os.Remove(filePath)
		c.JSON(http.StatusInternalServerError, models.ImageResponse{
			Success: false,
			Message: "Failed to save image metadata: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.ImageResponse{
		Success: true,
		Message: fmt.Sprintf("Image uploaded successfully from %s", source),
		Data:    image,
	})
}

// GetImage retrieves a single image by ID and type
func (ic *ImageController) GetImage(c *gin.Context) {
	imageType := models.ImageType(c.Param("type"))
	id := c.Param("id")

	// Validate image type (now accepts any non-empty string)
	if !isValidImageType(imageType) {
		c.JSON(http.StatusBadRequest, models.ImageResponse{
			Success: false,
			Message: "Invalid image type. Type must be a non-empty string.",
		})
		return
	}

	// Try database first
	image, err := ic.imageService.GetImage(id, imageType)
	if err != nil {
		// Fallback: search filesystem for matching file pattern
		pattern := fmt.Sprintf("%s_%s_*", imageType, id)
		matches, globErr := filepath.Glob(filepath.Join(ic.assetsPath, pattern))

		if globErr != nil || len(matches) == 0 {
			c.JSON(http.StatusNotFound, models.ImageResponse{
				Success: false,
				Message: "Image not found",
			})
			return
		}

		// Found file on disk — reconstruct metadata
		fileName := filepath.Base(matches[0])
		fileInfo, statErr := os.Stat(matches[0])
		if statErr != nil {
			c.JSON(http.StatusInternalServerError, models.ImageResponse{
				Success: false,
				Message: "Failed to read image file: " + statErr.Error(),
			})
			return
		}

		// Detect mime type from extension
		ext := filepath.Ext(fileName)
		mimeType := "image/jpeg"
		if ext == ".png" {
			mimeType = "image/png"
		}

		// Build URL
		baseURL := os.Getenv("BASE_URL")
		if baseURL == "" {
			baseURL = fmt.Sprintf("http://%s", c.Request.Host)
		}

		image = &models.Image{
			ID:       id,
			Type:     imageType,
			URL:      fmt.Sprintf("%s/assets/%s", baseURL, fileName),
			FileName: fileName,
			FileSize: fileInfo.Size(),
			MimeType: mimeType,
		}
	}

	c.JSON(http.StatusOK, models.ImageResponse{
		Success: true,
		Data:    image,
	})
}

// DeleteImage removes an image
func (ic *ImageController) DeleteImage(c *gin.Context) {
	imageType := models.ImageType(c.Param("type"))
	id := c.Param("id")

	// Validate image type (now accepts any non-empty string)
	if !isValidImageType(imageType) {
		c.JSON(http.StatusBadRequest, models.ImageResponse{
			Success: false,
			Message: "Invalid image type. Type must be a non-empty string.",
		})
		return
	}

	// Get image to find filename
	image, err := ic.imageService.GetImage(id, imageType)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ImageResponse{
			Success: false,
			Message: "Image not found",
		})
		return
	}

	// Delete file from assets
	filePath := filepath.Join(ic.assetsPath, image.FileName)
	os.Remove(filePath)

	// Delete from database
	if err := ic.imageService.DeleteImage(id, imageType); err != nil {
		c.JSON(http.StatusInternalServerError, models.ImageResponse{
			Success: false,
			Message: "Failed to delete image: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.ImageResponse{
		Success: true,
		Message: "Image deleted successfully",
	})
}

// ListImages lists all images with optional type filter
func (ic *ImageController) ListImages(c *gin.Context) {
	imageType := models.ImageType(c.Query("type"))

	var images []*models.Image
	var err error

	if imageType != "" && isValidImageType(imageType) {
		images, err = ic.imageService.GetImagesByType(imageType)
	} else {
		images, err = ic.imageService.GetAllImages()
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ImageResponse{
			Success: false,
			Message: "Failed to retrieve images: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"count":   len(images),
		"data":    images,
	})
}

// fetchImageFromURL downloads image from external URL
func (ic *ImageController) fetchImageFromURL(url string) ([]byte, string, string, int64, error) {
	// Validate URL
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return nil, "", "", 0, fmt.Errorf("invalid URL scheme")
	}

	// Download image
	resp, err := http.Get(url)
	if err != nil {
		return nil, "", "", 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "", "", 0, fmt.Errorf("HTTP %d: failed to fetch image", resp.StatusCode)
	}

	// Check content length (max 5MB)
	const maxSize = 5 * 1024 * 1024
	if resp.ContentLength > maxSize {
		return nil, "", "", 0, fmt.Errorf("image from URL exceeds 5MB limit")
	}

	// Read response body
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))
	if err != nil {
		return nil, "", "", 0, err
	}

	if int64(len(data)) > maxSize {
		return nil, "", "", 0, fmt.Errorf("image from URL exceeds 5MB limit")
	}

	// Determine mime type
	mimeType := resp.Header.Get("Content-Type")
	if mimeType == "" {
		// Try to detect from data
		mimeType = http.DetectContentType(data)
	}

	if !isValidMimeType(mimeType) {
		return nil, "", "", 0, fmt.Errorf("invalid image type from URL: %s", mimeType)
	}

	// Extract filename from URL or generate default
	fileName := filepath.Base(url)
	if fileName == "" || fileName == "." || fileName == "/" {
		ext := getExtensionFromMimeType(mimeType)
		fileName = "downloaded_image" + ext
	}

	return data, fileName, mimeType, int64(len(data)), nil
}

// Helper functions

// isValidImageType now accepts ANY non-empty string as valid type
// You can write whatever type you want: "menu", "profile", "hero_banner", "product_thumb", etc.
func isValidImageType(t models.ImageType) bool {
	return strings.TrimSpace(string(t)) != ""
}

func isValidMimeType(mime string) bool {
	validTypes := map[string]bool{
		"image/jpeg": true,
		"image/jpg":  true,
		"image/png":  true,
	}
	return validTypes[strings.ToLower(mime)]
}

func getExtensionFromMimeType(mime string) string {
	switch strings.ToLower(mime) {
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "image/png":
		return ".png"
	default:
		return ".jpg"
	}
}
