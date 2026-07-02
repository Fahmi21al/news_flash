// Package socialdown provides social media URL detection and local video storage
// for the Flash News Social Media Studio mode.
//
// Video acquisition is handled manually by the user (they download from the
// social media platform and upload via the UI), so this package only needs to:
//  1. Detect which platform a URL belongs to
//  2. Save the uploaded video bytes to a persistent temp directory
package socialdown

import (
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// Platform constants
const (
	PlatformTikTok    = "tiktok"
	PlatformInstagram = "instagram"
	PlatformYouTube   = "youtube"
	PlatformUnknown   = "unknown"
)

// UploadResult holds the result of saving an uploaded social media video.
type UploadResult struct {
	VideoPath string `json:"video_path"`
	Platform  string `json:"platform"`
}

// IsSocialMediaURL checks if the URL is a supported social media video URL.
func IsSocialMediaURL(rawURL string) bool {
	return DetectPlatform(rawURL) != PlatformUnknown
}

// DetectPlatform returns the detected platform name for a URL.
func DetectPlatform(rawURL string) string {
	u := strings.ToLower(rawURL)
	if strings.Contains(u, "tiktok.com") {
		return PlatformTikTok
	}
	if strings.Contains(u, "instagram.com") {
		return PlatformInstagram
	}
	if strings.Contains(u, "youtube.com/shorts") || strings.Contains(u, "youtu.be") {
		return PlatformYouTube
	}
	return PlatformUnknown
}

// getSocialUploadDir returns a persistent directory for user-uploaded social media videos.
func getSocialUploadDir() string {
	dir := filepath.Join(os.TempDir(), "flashnews_social_uploads")
	os.MkdirAll(dir, 0755)
	return dir
}

// SaveUploadedVideo saves a multipart file upload to a local directory.
// The file is stored with a unique name under the upload directory.
func SaveUploadedVideo(fileHeader *multipart.FileHeader, platform string) (*UploadResult, error) {
	if platform == PlatformUnknown || platform == "" {
		platform = "social"
	}

	src, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("gagal membuka file upload: %v", err)
	}
	defer src.Close()

	uploadDir := getSocialUploadDir()
	ext := filepath.Ext(fileHeader.Filename)
	if ext == "" {
		ext = ".mp4"
	}

	destFilename := fmt.Sprintf("%s_%s%s", platform, uuid.New().String()[:8], ext)
	destPath := filepath.Join(uploadDir, destFilename)

	dst, err := os.Create(destPath)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat file tujuan: %v", err)
	}
	defer dst.Close()

	written, err := io.Copy(dst, src)
	if err != nil {
		return nil, fmt.Errorf("gagal menyimpan file: %v", err)
	}

	log.Printf("[SocialUp] ✅ Video tersimpan: %s (%.1f MB, platform: %s)",
		destPath, float64(written)/1024/1024, platform)

	return &UploadResult{
		VideoPath: destPath,
		Platform:  platform,
	}, nil
}
