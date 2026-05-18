package video_controllers

import (
	"fmt"
	"net/http"
	"newly/models"
	video_service "newly/services/video"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

type VideoController struct {
	videoService *video_service.VideoService
}

func NewVideoController() *VideoController {
	return &VideoController{
		videoService: video_service.NewVideoService(),
	}
}

// POST /api/v1/videos/download
// Body: { "url": "...", "quality": "720", "audio_only": false }
func (vc *VideoController) Download(c *gin.Context) {
	var req models.DownloadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.VideoResponse{
			Success: false,
			Message: "Invalid request body: " + err.Error(),
		})
		return
	}

	if !isValidURL(req.URL) {
		c.JSON(http.StatusBadRequest, models.VideoResponse{
			Success: false,
			Message: "Invalid URL. Must start with http:// or https://",
		})
		return
	}

	video, err := vc.videoService.StartDownload(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.VideoResponse{
			Success: false,
			Message: "Failed to start download: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, models.VideoResponse{
		Success: true,
		Message: "Download started. Use GET /api/v1/videos/" + video.ID + " to track progress.",
		Data:    video,
	})
}

// GET /api/v1/videos/info?url=...
func (vc *VideoController) GetInfo(c *gin.Context) {
	videoURL := c.Query("url")
	if videoURL == "" || !isValidURL(videoURL) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Query param 'url' is required and must be a valid http/https URL",
		})
		return
	}

	info, err := vc.videoService.FetchInfo(videoURL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Failed to fetch video info: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    info,
	})
}

// GET /api/v1/videos/:id
func (vc *VideoController) GetVideo(c *gin.Context) {
	id := c.Param("id")
	video, err := vc.videoService.GetVideo(id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.VideoResponse{
			Success: false,
			Message: "Video not found",
		})
		return
	}

	// Attach a live download URL for completed videos
	if video.Status == models.VideoStatusCompleted && video.FileName != "" {
		baseURL := baseURL(c)
		video.DownloadURL = fmt.Sprintf("%s/videos/%s/file", baseURL, video.ID)
	}

	c.JSON(http.StatusOK, models.VideoResponse{
		Success: true,
		Data:    video,
	})
}

// GET /api/v1/videos
// Query params: status=completed|pending|downloading|failed
func (vc *VideoController) ListVideos(c *gin.Context) {
	status := c.Query("status")

	videos, err := vc.videoService.ListVideos(status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to list videos: " + err.Error(),
		})
		return
	}

	// Enrich download URLs
	base := baseURL(c)
	for _, v := range videos {
		if v.Status == models.VideoStatusCompleted && v.FileName != "" {
			v.DownloadURL = fmt.Sprintf("%s/videos/%s/file", base, v.ID)
		}
	}

	c.JSON(http.StatusOK, models.VideoListResponse{
		Success: true,
		Count:   len(videos),
		Data:    videos,
	})
}

// GET /api/v1/videos/:id/file  — stream / force-download the video file
func (vc *VideoController) ServeFile(c *gin.Context) {
	id := c.Param("id")
	video, err := vc.videoService.GetVideo(id)
	if err != nil || video.FileName == "" {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Video file not found"})
		return
	}

	if video.Status != models.VideoStatusCompleted {
		c.JSON(http.StatusConflict, gin.H{
			"success": false,
			"message": fmt.Sprintf("Video is not ready yet (status: %s)", video.Status),
		})
		return
	}

	filePath := filepath.Join(vc.videoService.VideosPath(), video.FileName)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "File not found on disk"})
		return
	}

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, video.FileName))
	c.File(filePath)
}

// DELETE /api/v1/videos/:id
func (vc *VideoController) DeleteVideo(c *gin.Context) {
	id := c.Param("id")

	if err := vc.videoService.DeleteVideo(id); err != nil {
		c.JSON(http.StatusNotFound, models.VideoResponse{
			Success: false,
			Message: "Failed to delete: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.VideoResponse{
		Success: true,
		Message: "Video deleted successfully",
	})
}

// ── helpers ───────────────────────────────────────────────────────────────────

func isValidURL(u string) bool {
	return strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://")
}

func baseURL(c *gin.Context) string {
	if b := os.Getenv("BASE_URL"); b != "" {
		return b
	}
	return fmt.Sprintf("http://%s", c.Request.Host)
}
