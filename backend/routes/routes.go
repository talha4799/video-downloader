package routes

import (
	"net/http"
	controllers "newly/controller"
	video_controllers "newly/controller/downloader"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	// ── Controllers ──────────────────────────────────────────────────────────────
	imageController := controllers.NewImageController()
	videoController := video_controllers.NewVideoController()

	// ── API v1 ───────────────────────────────────────────────────────────────────
	api := router.Group("/api/v1")
	{
		// ── Image routes ─────────────────────────────────────────────────────────
		images := api.Group("/images")
		{
			// POST   /api/v1/images/upload
			// Form data: type (required), id (required), url (optional), image (file, optional)
			images.POST("/upload", imageController.UploadImage)

			// GET    /api/v1/images?type=menu
			images.GET("", imageController.ListImages)

			// GET    /api/v1/images/:type/:id
			images.GET("/:type/:id", imageController.GetImage)

			// DELETE /api/v1/images/:type/:id
			images.DELETE("/:type/:id", imageController.DeleteImage)
		}

		// ── Video routes ──────────────────────────────────────────────────────────
		videos := api.Group("/videos")
		{
			// POST   /api/v1/videos/download
			// Body (JSON): { "url": "https://...", "quality": "720", "audio_only": false }
			// Supported qualities: best | 1080 | 720 | 480 | 360 | audio
			// Returns immediately with status=pending; download runs in background.
			videos.POST("/download", videoController.Download)

			// GET    /api/v1/videos/info?url=https://...
			// Fetches video metadata (title, duration, available formats) without downloading.
			videos.GET("/info", videoController.GetInfo)

			// GET    /api/v1/videos
			// Query params: ?status=pending|downloading|completed|failed
			videos.GET("", videoController.ListVideos)

			// GET    /api/v1/videos/:id
			// Returns the video record including a download_url when status=completed.
			videos.GET("/:id", videoController.GetVideo)

			// GET    /api/v1/videos/:id/file
			// Streams / force-downloads the actual video file.
			videos.GET("/:id/file", videoController.ServeFile)

			// DELETE /api/v1/videos/:id
			// Deletes the DB record and the file on disk.
			videos.DELETE("/:id", videoController.DeleteVideo)
		}
	}

	// ── Static file serving ───────────────────────────────────────────────────────
	router.Static("/assets", "./assets") // uploaded images

	// ⚠️  DO NOT add router.Static("/videos", "./videos") here.
	// That static route conflicts with GET /api/v1/videos/:id/file and causes 404s.
	// Video files are served through the API handler above which validates
	// status and sets Content-Disposition before streaming.

	// ── Health check ─────────────────────────────────────────────────────────────
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "cheesy-bites-api",
		})
	})
}
