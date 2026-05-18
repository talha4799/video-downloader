package models

import (
	"time"
)

type ImageType string

// Predefined types for convenience - you can use any string you want
const (
	ImageTypeMenu    ImageType = "menu"
	ImageTypeProfile ImageType = "profile"
	ImageTypeBanner  ImageType = "banner"
	ImageTypeLogo    ImageType = "logo"
	ImageTypeOther   ImageType = "other"
)

type Image struct {
	ID        string    `json:"id" bson:"id"`
	Type      ImageType `json:"type" bson:"type"`
	URL       string    `json:"url" bson:"url"`
	FileName  string    `json:"file_name" bson:"file_name"`
	FileSize  int64     `json:"file_size" bson:"file_size"`
	MimeType  string    `json:"mime_type" bson:"mime_type"`
	Width     int       `json:"width,omitempty" bson:"width,omitempty"`
	Height    int       `json:"height,omitempty" bson:"height,omitempty"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
}

type UploadImageRequest struct {
	Type ImageType `form:"type" binding:"required"`
	ID   string    `form:"id" binding:"required"`
	URL  string    `form:"url"` // Optional: if provided, fetch from URL instead of file upload
}

type ImageResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    *Image `json:"data,omitempty"`
}

type VideoStatus string

const (
	VideoStatusPending     VideoStatus = "pending"
	VideoStatusDownloading VideoStatus = "downloading"
	VideoStatusCompleted   VideoStatus = "completed"
	VideoStatusFailed      VideoStatus = "failed"
)

type VideoQuality string

const (
	VideoQualityBest  VideoQuality = "best"
	VideoQuality1080p VideoQuality = "1080"
	VideoQuality720p  VideoQuality = "720"
	VideoQuality480p  VideoQuality = "480"
	VideoQuality360p  VideoQuality = "360"
	VideoQualityAudio VideoQuality = "audio" // audio-only (mp3)
)

// Video represents a downloaded video record
type Video struct {
	ID          string       `json:"id" db:"id"`
	URL         string       `json:"url" db:"url"`
	Title       string       `json:"title" db:"title"`
	Description string       `json:"description,omitempty" db:"description"`
	Platform    string       `json:"platform" db:"platform"` // youtube, twitter, instagram, etc.
	Quality     VideoQuality `json:"quality" db:"quality"`
	Format      string       `json:"format" db:"format"` // mp4, mp3, webm
	FileName    string       `json:"file_name" db:"file_name"`
	FileSize    int64        `json:"file_size" db:"file_size"`
	Duration    int          `json:"duration,omitempty" db:"duration"` // seconds
	Thumbnail   string       `json:"thumbnail,omitempty" db:"thumbnail"`
	DownloadURL string       `json:"download_url" db:"download_url"`
	Status      VideoStatus  `json:"status" db:"status"`
	ErrorMsg    string       `json:"error,omitempty" db:"error_msg"`
	CreatedAt   time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at" db:"updated_at"`
}

// DownloadRequest is the request body for starting a download
type DownloadRequest struct {
	URL       string       `json:"url" binding:"required"`
	Quality   VideoQuality `json:"quality"`    // default: best
	Format    string       `json:"format"`     // default: mp4
	AudioOnly bool         `json:"audio_only"` // extract audio only
}

// VideoResponse is the API response wrapper
type VideoResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    *Video `json:"data,omitempty"`
}

// VideoListResponse is the list API response
type VideoListResponse struct {
	Success bool     `json:"success"`
	Count   int      `json:"count"`
	Data    []*Video `json:"data"`
}

// VideoInfo holds metadata fetched before downloading
type VideoInfo struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Duration    int               `json:"duration"`
	Thumbnail   string            `json:"thumbnail"`
	Platform    string            `json:"platform"`
	Formats     []VideoFormatInfo `json:"formats"`
}

type VideoFormatInfo struct {
	FormatID  string `json:"format_id"`
	Extension string `json:"ext"`
	Quality   string `json:"quality"`
	Filesize  int64  `json:"filesize"`
	VCodec    string `json:"vcodec"`
	ACodec    string `json:"acodec"`
}
