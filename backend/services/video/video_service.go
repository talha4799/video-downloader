package services

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"newly/db"
	"newly/models"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

type VideoService struct {
	db         *sql.DB
	videosPath string
}

func NewVideoService() *VideoService {
	videosPath := os.Getenv("VIDEOS_PATH")
	if videosPath == "" {
		videosPath = "./videos"
	}

	if err := os.MkdirAll(videosPath, os.ModePerm); err != nil {
		panic(fmt.Sprintf("failed to create videos directory: %v", err))
	}

	return &VideoService{
		db:         db.DB,
		videosPath: videosPath,
	}
}

// ── Public helpers ────────────────────────────────────────────────────────────

// StartDownload persists a pending record and kicks off an async download.
func (vs *VideoService) StartDownload(req *models.DownloadRequest) (*models.Video, error) {
	if err := vs.checkYtDlp(); err != nil {
		return nil, err
	}

	quality := req.Quality
	if quality == "" {
		quality = models.VideoQualityBest
	}
	format := req.Format
	if format == "" {
		if req.AudioOnly {
			format = "mp3"
		} else {
			format = "mp4"
		}
	}
	if req.AudioOnly {
		quality = models.VideoQualityAudio
	}

	video := &models.Video{
		ID:        uuid.New().String(),
		URL:       req.URL,
		Quality:   quality,
		Format:    format,
		Status:    models.VideoStatusPending,
		Platform:  detectPlatform(req.URL),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := vs.saveVideo(video); err != nil {
		return nil, fmt.Errorf("failed to persist video record: %w", err)
	}

	// Run download in background
	go vs.runDownload(video)

	return video, nil
}

// FetchInfo returns metadata for a URL without downloading.
func (vs *VideoService) FetchInfo(videoURL string) (*models.VideoInfo, error) {
	if err := vs.checkYtDlp(); err != nil {
		return nil, err
	}

	cmd := exec.Command("yt-dlp",
		"--dump-json",
		"--no-playlist",
		"--no-warnings",
		videoURL,
	)

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("yt-dlp info fetch failed: %w", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(out, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse yt-dlp JSON: %w", err)
	}

	info := &models.VideoInfo{
		Title:       stringField(raw, "title"),
		Description: stringField(raw, "description"),
		Thumbnail:   stringField(raw, "thumbnail"),
		Platform:    stringField(raw, "extractor_key"),
		Duration:    intField(raw, "duration"),
	}

	// Parse available formats
	if fmts, ok := raw["formats"].([]interface{}); ok {
		for _, f := range fmts {
			fm, ok := f.(map[string]interface{})
			if !ok {
				continue
			}
			info.Formats = append(info.Formats, models.VideoFormatInfo{
				FormatID:  stringField(fm, "format_id"),
				Extension: stringField(fm, "ext"),
				Quality:   stringField(fm, "format_note"),
				VCodec:    stringField(fm, "vcodec"),
				ACodec:    stringField(fm, "acodec"),
				Filesize:  int64Field(fm, "filesize"),
			})
		}
	}

	return info, nil
}

// GetVideo retrieves a single video record by ID.
func (vs *VideoService) GetVideo(id string) (*models.Video, error) {
	row := vs.db.QueryRow(`
		SELECT id, url, title, description, platform, quality, format,
		       file_name, file_size, duration, thumbnail, download_url,
		       status, error_msg, created_at, updated_at
		FROM videos WHERE id = ?`, id)

	return scanVideo(row)
}

// ListVideos returns all video records, optionally filtered by status.
func (vs *VideoService) ListVideos(status string) ([]*models.Video, error) {
	var rows *sql.Rows
	var err error

	if status != "" {
		rows, err = vs.db.Query(`
			SELECT id, url, title, description, platform, quality, format,
			       file_name, file_size, duration, thumbnail, download_url,
			       status, error_msg, created_at, updated_at
			FROM videos WHERE status = ? ORDER BY created_at DESC`, status)
	} else {
		rows, err = vs.db.Query(`
			SELECT id, url, title, description, platform, quality, format,
			       file_name, file_size, duration, thumbnail, download_url,
			       status, error_msg, created_at, updated_at
			FROM videos ORDER BY created_at DESC`)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var videos []*models.Video
	for rows.Next() {
		v, err := scanVideoRows(rows)
		if err != nil {
			return nil, err
		}
		videos = append(videos, v)
	}
	return videos, nil
}

// DeleteVideo removes the DB record and the file on disk.
func (vs *VideoService) DeleteVideo(id string) error {
	video, err := vs.GetVideo(id)
	if err != nil {
		return fmt.Errorf("video not found: %w", err)
	}

	// Remove file
	if video.FileName != "" {
		fp := filepath.Join(vs.videosPath, video.FileName)
		_ = os.Remove(fp)
	}

	_, err = vs.db.Exec(`DELETE FROM videos WHERE id = ?`, id)
	return err
}

// VideosPath returns the directory where video files are stored.
func (vs *VideoService) VideosPath() string {
	return vs.videosPath
}

// ── Internal ──────────────────────────────────────────────────────────────────

func (vs *VideoService) runDownload(video *models.Video) {
	// Update status → downloading
	vs.updateStatus(video.ID, models.VideoStatusDownloading, "")

	// Fetch metadata first
	info, err := vs.FetchInfo(video.URL)
	if err != nil {
		log.Printf("⚠️  metadata fetch failed for %s: %v", video.ID, err)
	} else {
		video.Title = info.Title
		video.Description = info.Description
		video.Thumbnail = info.Thumbnail
		video.Duration = info.Duration
		if video.Platform == "" {
			video.Platform = info.Platform
		}
		vs.updateMeta(video)
	}

	// Build yt-dlp arguments
	args := vs.buildArgs(video)

	log.Printf("▶️  yt-dlp %s", strings.Join(args, " "))
	cmd := exec.Command("yt-dlp", args...)
	out, err := cmd.CombinedOutput()

	if err != nil {
		errMsg := fmt.Sprintf("yt-dlp error: %v — %s", err, string(out))
		log.Printf("❌ download failed [%s]: %s", video.ID, errMsg)
		vs.updateStatus(video.ID, models.VideoStatusFailed, errMsg)
		return
	}

	// Locate the downloaded file
	fileName, fileSize, err := vs.findDownloadedFile(video)
	if err != nil {
		vs.updateStatus(video.ID, models.VideoStatusFailed, "file not found after download: "+err.Error())
		return
	}

	video.FileName = fileName
	video.FileSize = fileSize
	vs.finalise(video)
}

func (vs *VideoService) buildArgs(video *models.Video) []string {
	outputTmpl := filepath.Join(vs.videosPath, fmt.Sprintf("%s_%%(ext)s", video.ID))

	args := []string{
		"--no-playlist",
		"--no-warnings",
		// Embed all available subtitles and metadata
		"--add-metadata",
		"-o", outputTmpl,
	}

	if video.Quality == models.VideoQualityAudio {
		// Audio-only: extract best audio and convert to mp3
		args = append(args,
			"-x",
			"--audio-format", "mp3",
			"--audio-quality", "0", // 0 = best VBR quality
		)
	} else {
		q := string(video.Quality)

		// Format selector strategy:
		// 1. Prefer mp4 video + m4a audio  (best compatibility, no re-encode needed)
		// 2. Fall back to any video + any audio with same container
		// 3. Last resort: single best stream that already has both video+audio
		//
		// The key fix: drop the [ext=m4a] audio constraint — YouTube often
		// serves audio as opus/webm. Without this fallback the merge step
		// picks a video-only stream and produces a file with no audio.
		var formatSelector string
		if q == "" || q == string(models.VideoQualityBest) {
			formatSelector = "bestvideo[ext=mp4]+bestaudio[ext=m4a]/" +
				"bestvideo[ext=mp4]+bestaudio/" +
				"bestvideo+bestaudio/" +
				"best"
		} else {
			formatSelector = fmt.Sprintf(
				"bestvideo[height<=%s][ext=mp4]+bestaudio[ext=m4a]/"+
					"bestvideo[height<=%s][ext=mp4]+bestaudio/"+
					"bestvideo[height<=%s]+bestaudio/"+
					"best[height<=%s]/best",
				q, q, q, q,
			)
		}

		args = append(args,
			"-f", formatSelector,
			"--merge-output-format", "mp4",
			// Re-encode audio to aac if the merged container needs it
			// (e.g. when audio was opus and we are forcing mp4 output)
			"--postprocessor-args", "ffmpeg:-c:a aac -b:a 192k",
		)
	}

	args = append(args, video.URL)
	return args
}

func (vs *VideoService) findDownloadedFile(video *models.Video) (string, int64, error) {
	pattern := filepath.Join(vs.videosPath, video.ID+"_*")
	matches, err := filepath.Glob(pattern)
	if err != nil || len(matches) == 0 {
		return "", 0, fmt.Errorf("no file matching %s", pattern)
	}

	// Pick the largest file (in case of partial temps)
	var best string
	var bestSize int64
	for _, m := range matches {
		fi, err := os.Stat(m)
		if err != nil {
			continue
		}
		if fi.Size() > bestSize {
			bestSize = fi.Size()
			best = m
		}
	}

	return filepath.Base(best), bestSize, nil
}

func (vs *VideoService) finalise(video *models.Video) {
	_, err := vs.db.Exec(`
		UPDATE videos SET
			title        = ?,
			description  = ?,
			platform     = ?,
			thumbnail    = ?,
			duration     = ?,
			file_name    = ?,
			file_size    = ?,
			status       = ?,
			error_msg    = '',
			updated_at   = ?
		WHERE id = ?`,
		video.Title, video.Description, video.Platform,
		video.Thumbnail, video.Duration,
		video.FileName, video.FileSize,
		models.VideoStatusCompleted,
		time.Now(), video.ID,
	)
	if err != nil {
		log.Printf("❌ failed to finalise video [%s]: %v", video.ID, err)
	} else {
		log.Printf("✅ download complete [%s] → %s", video.ID, video.FileName)
	}
}

func (vs *VideoService) saveVideo(v *models.Video) error {
	_, err := vs.db.Exec(`
		INSERT INTO videos (id, url, title, description, platform, quality, format,
		                    file_name, file_size, duration, thumbnail, download_url,
		                    status, error_msg, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		v.ID, v.URL, v.Title, v.Description, v.Platform,
		v.Quality, v.Format, v.FileName, v.FileSize,
		v.Duration, v.Thumbnail, v.DownloadURL,
		v.Status, v.ErrorMsg, v.CreatedAt, v.UpdatedAt,
	)
	return err
}

func (vs *VideoService) updateStatus(id string, status models.VideoStatus, errMsg string) {
	vs.db.Exec(`UPDATE videos SET status = ?, error_msg = ?, updated_at = ? WHERE id = ?`,
		status, errMsg, time.Now(), id)
}

func (vs *VideoService) updateMeta(v *models.Video) {
	vs.db.Exec(`UPDATE videos SET title=?, description=?, thumbnail=?, duration=?, platform=?, updated_at=? WHERE id=?`,
		v.Title, v.Description, v.Thumbnail, v.Duration, v.Platform, time.Now(), v.ID)
}

func (vs *VideoService) checkYtDlp() error {
	if _, err := exec.LookPath("yt-dlp"); err != nil {
		return fmt.Errorf("yt-dlp is not installed or not in PATH. Install it with: pip install yt-dlp")
	}
	return nil
}

// ── Scan helpers ──────────────────────────────────────────────────────────────

type scanner interface {
	Scan(dest ...interface{}) error
}

func scanVideo(row *sql.Row) (*models.Video, error) {
	v := &models.Video{}
	err := row.Scan(
		&v.ID, &v.URL, &v.Title, &v.Description, &v.Platform,
		&v.Quality, &v.Format, &v.FileName, &v.FileSize,
		&v.Duration, &v.Thumbnail, &v.DownloadURL,
		&v.Status, &v.ErrorMsg, &v.CreatedAt, &v.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("video not found")
	}
	return v, err
}

func scanVideoRows(rows *sql.Rows) (*models.Video, error) {
	v := &models.Video{}
	err := rows.Scan(
		&v.ID, &v.URL, &v.Title, &v.Description, &v.Platform,
		&v.Quality, &v.Format, &v.FileName, &v.FileSize,
		&v.Duration, &v.Thumbnail, &v.DownloadURL,
		&v.Status, &v.ErrorMsg, &v.CreatedAt, &v.UpdatedAt,
	)
	return v, err
}

// ── Utility ───────────────────────────────────────────────────────────────────

func detectPlatform(url string) string {
	url = strings.ToLower(url)
	switch {
	case strings.Contains(url, "youtube.com") || strings.Contains(url, "youtu.be"):
		return "youtube"
	case strings.Contains(url, "twitter.com") || strings.Contains(url, "x.com"):
		return "twitter"
	case strings.Contains(url, "instagram.com"):
		return "instagram"
	case strings.Contains(url, "tiktok.com"):
		return "tiktok"
	case strings.Contains(url, "facebook.com") || strings.Contains(url, "fb.watch"):
		return "facebook"
	case strings.Contains(url, "vimeo.com"):
		return "vimeo"
	case strings.Contains(url, "dailymotion.com"):
		return "dailymotion"
	default:
		return "other"
	}
}

func stringField(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func intField(m map[string]interface{}, key string) int {
	if v, ok := m[key]; ok {
		switch n := v.(type) {
		case float64:
			return int(n)
		case int:
			return n
		}
	}
	return 0
}

func int64Field(m map[string]interface{}, key string) int64 {
	if v, ok := m[key]; ok {
		if n, ok := v.(float64); ok {
			return int64(n)
		}
	}
	return 0
}
