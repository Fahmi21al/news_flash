package api

import (
	"encoding/json"
	"flashnews-api/internal/pkg/ai"
	"flashnews-api/internal/pkg/ffmpeg"
	"flashnews-api/internal/pkg/scheduler"
	"flashnews-api/internal/pkg/scraper"
	"flashnews-api/internal/pkg/socialdown"
	ttupload "flashnews-api/internal/pkg/tiktok"
	"flashnews-api/internal/pkg/trends"
	"flashnews-api/internal/pkg/tts"
	ytupload "flashnews-api/internal/pkg/youtube"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api/v1")

	api.Get("/news", func(c *fiber.Ctx) error {
		source := c.Query("source", "Detik.com")
		category := c.Query("category", "Nasional")

		items, err := scraper.ScrapeTrendingNews(source, category)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to scrape news"})
		}

		return c.JSON(fiber.Map{"data": items})
	})

	api.Post("/generate-script", func(c *fiber.Ctx) error {
		var payload struct {
			Content string `json:"content"`
			Style   string `json:"style"` // "informal" (default) or "formal"
		}
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		script, err := ai.GenerateNewsScript(payload.Content, payload.Style)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"data": script})
	})

	api.Post("/generate-sports-package", func(c *fiber.Ctx) error {
		var payload struct {
			Content string `json:"content"`
		}
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}
		if payload.Content == "" {
			return c.Status(400).JSON(fiber.Map{"error": "Konten berita tidak boleh kosong"})
		}

		pkg, err := ai.GenerateSportsPackage(payload.Content)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"data": pkg})
	})

	api.Post("/regenerate-slide", func(c *fiber.Ctx) error {
		var payload struct {
			Content   string `json:"content"`
			SlideNum  int    `json:"slide_num"`
			SlideType string `json:"slide_type"`
		}
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		prompt := fmt.Sprintf(`Berdasarkan berita ini: "%s"
		Buatkan SATU kalimat %s untuk slide %d video berita pendek (18-25 kata).
		Output HANYA teks kalimatnya saja, tanpa tanda kutip, tanpa formatting.`, payload.Content, payload.SlideType, payload.SlideNum)

		result, err := ai.GenerateRawText(prompt)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"text": result})
	})

	api.Post("/generate-tts", func(c *fiber.Ctx) error {
		var payload struct {
			Text         string  `json:"text"`
			VoiceName    string  `json:"voice_name"`
			SpeakingRate float64 `json:"speaking_rate"`
		}
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		audioData, err := tts.GenerateAudio(payload.Text, payload.VoiceName, payload.SpeakingRate)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"audioBase64": audioData})
	})

	// ─── TTS Settings ───

	api.Get("/tts/config", func(c *fiber.Ctx) error {
		return c.JSON(tts.GetConfig())
	})

	api.Put("/tts/config", func(c *fiber.Ctx) error {
		var cfg tts.TTSConfig
		if err := c.BodyParser(&cfg); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}
		if err := tts.SaveConfig(&cfg); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(cfg)
	})

	// List available Edge TTS voices
	api.Get("/tts/edge-voices", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"voices": tts.EdgeTTSVoices})
	})

	// Test a specific TTS provider directly (bypass cascade)
	api.Post("/tts/test-provider", func(c *fiber.Ctx) error {
		var payload struct {
			Text     string `json:"text"`
			Provider string `json:"provider"` // "gemini", "edge-tts"
			Voice    string `json:"voice"`
		}
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}
		if payload.Text == "" {
			return c.Status(400).JSON(fiber.Map{"error": "text required"})
		}

		var audioData string
		var err error

		switch payload.Provider {
		case "gemini":
			audioData, err = tts.GenerateWithGeminiExported(payload.Text, payload.Voice)
		case "edge-tts":
			audioData, err = tts.GenerateWithEdgeTTSExported(payload.Text)
		default:
			return c.Status(400).JSON(fiber.Map{"error": "provider tidak valid (gemini/edge-tts)"})
		}

		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"audioBase64": audioData, "provider": payload.Provider})
	})

	// Generate AI-powered description & hashtags
	api.Post("/generate-metadata", func(c *fiber.Ctx) error {
		var payload struct {
			Title      string `json:"title"`
			Slide1     string `json:"slide_1"`
			Slide2     string `json:"slide_2"`
			Slide3     string `json:"slide_3"`
			Category   string `json:"category"`
			SourceName string `json:"source_name"`
			ArticleURL string `json:"article_url"`
		}
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		result, err := ai.GenerateMetadata(payload.Title, payload.Slide1, payload.Slide2, payload.Slide3, payload.Category, payload.SourceName, payload.ArticleURL)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"data": result})
	})

	// ─── Custom URL Scraper ───

	api.Post("/scrape-url", func(c *fiber.Ctx) error {
		var payload struct {
			URL string `json:"url"`
		}
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}
		if payload.URL == "" {
			return c.Status(400).JSON(fiber.Map{"error": "URL tidak boleh kosong"})
		}

		item, err := scraper.ScrapeFromURL(payload.URL)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"data": item})
	})

	// ─── Backsound Audio Search ───

	api.Get("/search-audio", func(c *fiber.Ctx) error {
		query := c.Query("q", "calm background music")
		perPage := c.QueryInt("per_page", 15)
		source := c.Query("source", "pexels") // "pexels" or "pixabay"

		if source == "pixabay" {
			result, err := scraper.SearchPixabayAudio(query, perPage)
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			// Normalize Pixabay hits to a common shape
			type AudioItem struct {
				ID       int    `json:"id"`
				Title    string `json:"title"`
				Duration int    `json:"duration"`
				URL      string `json:"url"`
				Artist   string `json:"artist"`
				Source   string `json:"source"`
			}
			var items []AudioItem
			for _, h := range result.Hits {
				items = append(items, AudioItem{
					ID:       h.ID,
					Title:    h.Title,
					Duration: h.Duration,
					URL:      h.URL,
					Artist:   h.User,
					Source:   "pixabay",
				})
			}
			return c.JSON(fiber.Map{"data": items, "source": "pixabay"})
		}

		// Default: Pexels Audio
		result, err := scraper.SearchPexelsAudio(query, perPage)
		if err != nil {
			// If Pexels audio not available, auto-fallback to Pixabay
			if strings.Contains(err.Error(), "pexels_audio_not_available") {
				pxResult, pxErr := scraper.SearchPixabayAudio(query, perPage)
				if pxErr != nil {
					return c.Status(500).JSON(fiber.Map{"error": "Pexels & Pixabay audio tidak tersedia: " + pxErr.Error()})
				}
				type AudioItem struct {
					ID       int    `json:"id"`
					Title    string `json:"title"`
					Duration int    `json:"duration"`
					URL      string `json:"url"`
					Artist   string `json:"artist"`
					Source   string `json:"source"`
				}
				var items []AudioItem
				for _, h := range pxResult.Hits {
					items = append(items, AudioItem{
						ID:       h.ID,
						Title:    h.Title,
						Duration: h.Duration,
						URL:      h.URL,
						Artist:   h.User,
						Source:   "pixabay",
					})
				}
				return c.JSON(fiber.Map{"data": items, "source": "pixabay_fallback"})
			}
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		// Normalize Pexels audio response
		type AudioItem struct {
			ID       int    `json:"id"`
			Title    string `json:"title"`
			Duration int    `json:"duration"`
			URL      string `json:"url"`
			Artist   string `json:"artist"`
			Source   string `json:"source"`
		}
		var items []AudioItem
		for _, a := range result.Audio {
			audioURL := ""
			for _, f := range a.AudioFiles {
				if f.Link != "" {
					audioURL = f.Link
					break
				}
			}
			items = append(items, AudioItem{
				ID:       a.ID,
				Title:    a.Title,
				Duration: a.Duration,
				URL:      audioURL,
				Artist:   a.User.Name,
				Source:   "pexels",
			})
		}
		return c.JSON(fiber.Map{"data": items, "source": "pexels"})
	})

	api.Get("/search-background", func(c *fiber.Ctx) error {
		query := c.Query("q", "news background abstract")
		perPage := c.QueryInt("per_page", 15)

		result, err := scraper.SearchPexelsVideos(query, perPage)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"data": result.Videos})
	})

	// Search Pexels photos (for slide 1 fallback when no news image)
	api.Get("/search-photos", func(c *fiber.Ctx) error {
		query := c.Query("q", "news")
		perPage := c.QueryInt("per_page", 15)

		result, err := scraper.SearchPexelsPhotos(query, perPage)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"data": result.Photos})
	})

	// ─── Per-Slide Rendering ───

	api.Post("/render-slide", func(c *fiber.Ctx) error {
		var payload ffmpeg.SingleSlideRequest
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		result, err := ffmpeg.RenderSingleSlide(payload)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{
			"output_path": result.OutputPath,
			"duration":    result.Duration,
		})
	})

	// Stream video for preview (inline, not attachment)
	api.Get("/preview-video", func(c *fiber.Ctx) error {
		filePath := c.Query("path", "")
		if filePath == "" {
			return c.Status(400).JSON(fiber.Map{"error": "No path specified"})
		}

		absPath, _ := filepath.Abs(filePath)
		if !strings.HasPrefix(absPath, os.TempDir()) {
			return c.Status(403).JSON(fiber.Map{"error": "Access denied"})
		}

		if _, err := os.Stat(absPath); os.IsNotExist(err) {
			return c.Status(404).JSON(fiber.Map{"error": "File not found"})
		}

		c.Set("Content-Type", "video/mp4")
		c.Set("Content-Disposition", "inline")
		c.Set("Accept-Ranges", "bytes")

		return c.SendFile(absPath)
	})

	// Concat pre-rendered slides into final video
	api.Post("/concat-slides", func(c *fiber.Ctx) error {
		var payload ffmpeg.ConcatRequest
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		outputPath, err := ffmpeg.ConcatSlides(payload)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{
			"output_path": outputPath,
			"filename":    filepath.Base(outputPath),
		})
	})

	// Legacy full export (renders all + concat in one call)
	api.Post("/export-video", func(c *fiber.Ctx) error {
		var payload ffmpeg.ExportRequest
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		outputPath, err := ffmpeg.RenderVideo(payload)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{
			"output_path": outputPath,
			"filename":    filepath.Base(outputPath),
		})
	})

	api.Get("/download-video", func(c *fiber.Ctx) error {
		filePath := c.Query("path", "")
		if filePath == "" {
			return c.Status(400).JSON(fiber.Map{"error": "No path specified"})
		}

		absPath, _ := filepath.Abs(filePath)
		if !strings.HasPrefix(absPath, os.TempDir()) {
			return c.Status(403).JSON(fiber.Map{"error": "Access denied"})
		}

		if _, err := os.Stat(absPath); os.IsNotExist(err) {
			return c.Status(404).JSON(fiber.Map{"error": "File not found"})
		}

		filename := filepath.Base(absPath)
		re := regexp.MustCompile(`[^a-zA-Z0-9._\-]`)
		safeFilename := re.ReplaceAllString(filename, "_")

		c.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, safeFilename, url.PathEscape(filename)))
		c.Set("Content-Type", "video/mp4")

		return c.SendFile(absPath)
	})

	// ─── YouTube Upload ───

	api.Get("/youtube/status", func(c *fiber.Ctx) error {
		channels, _ := ytupload.ListConnectedChannels()
		return c.JSON(fiber.Map{
			"configured":    ytupload.IsConfigured(),
			"authenticated": ytupload.HasToken(),
			"channels":      channels,
		})
	})

	api.Get("/youtube/channels", func(c *fiber.Ctx) error {
		channels, err := ytupload.ListConnectedChannels()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"channels": channels})
	})

	api.Get("/youtube/channel-info", func(c *fiber.Ctx) error {
		info, err := ytupload.GetChannelInfo()
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(info)
	})

	api.Delete("/youtube/disconnect", func(c *fiber.Ctx) error {
		channelID := c.Query("channel_id", "")
		if channelID != "" {
			if err := ytupload.DisconnectChannel(channelID); err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
		} else {
			if err := ytupload.DisconnectAccount(); err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
		}
		return c.JSON(fiber.Map{"status": "disconnected"})
	})

	api.Get("/youtube/auth-url", func(c *fiber.Ctx) error {
		authURL, err := ytupload.GetAuthURL()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		go ytupload.HandleCallback()
		return c.JSON(fiber.Map{"url": authURL})
	})

	api.Post("/youtube/upload", func(c *fiber.Ctx) error {
		var payload ytupload.UploadRequest
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		absPath, _ := filepath.Abs(payload.VideoPath)
		if !strings.HasPrefix(absPath, os.TempDir()) {
			return c.Status(403).JSON(fiber.Map{"error": "Access denied"})
		}

		result, err := ytupload.UploadVideo(payload)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		// Invalidate YouTube upload count cache after successful upload
		ytupload.InvalidateUploadCountCache()

		return c.JSON(fiber.Map{
			"video_id": result.VideoID,
			"url":      result.URL,
		})
	})

	// ─── TikTok Upload ───

	api.Get("/tiktok/status", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"configured":    ttupload.IsConfigured(),
			"authenticated": ttupload.HasToken(),
		})
	})

	api.Get("/tiktok/auth-url", func(c *fiber.Ctx) error {
		authURL, err := ttupload.GetAuthURL()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		go ttupload.HandleCallback()
		return c.JSON(fiber.Map{"url": authURL})
	})

	api.Get("/tiktok/user-info", func(c *fiber.Ctx) error {
		info, err := ttupload.GetUserInfo()
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(info)
	})

	api.Post("/tiktok/upload", func(c *fiber.Ctx) error {
		var payload ttupload.UploadRequest
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		absPath, _ := filepath.Abs(payload.VideoPath)
		if !strings.HasPrefix(absPath, os.TempDir()) {
			return c.Status(403).JSON(fiber.Map{"error": "Access denied"})
		}

		result, err := ttupload.UploadVideo(payload)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{
			"publish_id": result.PublishID,
			"status":     result.Status,
		})
	})

	api.Get("/tiktok/publish-status", func(c *fiber.Ctx) error {
		publishID := c.Query("publish_id", "")
		if publishID == "" {
			return c.Status(400).JSON(fiber.Map{"error": "publish_id required"})
		}
		status, err := ttupload.GetPublishStatus(publishID)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"status": status})
	})

	api.Delete("/tiktok/disconnect", func(c *fiber.Ctx) error {
		if err := ttupload.DisconnectAccount(); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"status": "disconnected"})
	})

	// ─── Cleanup ───

	api.Delete("/cleanup", func(c *fiber.Ctx) error {
		result, err := ffmpeg.CleanupRenderedFiles()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{
			"deleted_dirs":   result.DeletedDirs,
			"freed_space_mb": fmt.Sprintf("%.2f", result.FreedSpaceMB),
		})
	})

	// ─── AI Provider Info ───

	api.Get("/ai/providers", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"providers": ai.GetProviderInfo(),
			"order":     ai.GetProviderOrder(),
		})
	})

	// ─── Scheduler ───

	api.Get("/scheduler/config", func(c *fiber.Ctx) error {
		config, err := scheduler.LoadConfig()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(config)
	})

	api.Put("/scheduler/config", func(c *fiber.Ctx) error {
		var config scheduler.SchedulerConfig
		if err := c.BodyParser(&config); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}
		if err := scheduler.SaveConfig(&config); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(config)
	})

	api.Post("/scheduler/schedule", func(c *fiber.Ctx) error {
		var entry scheduler.ScheduleEntry
		if err := c.BodyParser(&entry); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}
		config, err := scheduler.AddSchedule(entry)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(config)
	})

	api.Delete("/scheduler/schedule/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		config, err := scheduler.DeleteSchedule(id)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(config)
	})

	api.Post("/scheduler/run-now", func(c *fiber.Ctx) error {
		var body struct {
			ScheduleID string `json:"schedule_id"`
		}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}
		sched := scheduler.GetInstance()
		if err := sched.RunNow(body.ScheduleID); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"status": "triggered"})
	})

	api.Get("/scheduler/status", func(c *fiber.Ctx) error {
		sched := scheduler.GetInstance()
		return c.JSON(sched.GetStatus())
	})

	api.Get("/scheduler/history", func(c *fiber.Ctx) error {
		entries, err := scheduler.GetTodayHistory()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"entries": entries})
	})

	api.Delete("/scheduler/history", func(c *fiber.Ctx) error {
		if err := scheduler.ClearHistory(); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"status": "cleared"})
	})

	// ─── Keywords ───

	api.Get("/scheduler/keywords", func(c *fiber.Ctx) error {
		config, err := scheduler.LoadKeywordsConfig()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(config)
	})

	api.Put("/scheduler/keywords", func(c *fiber.Ctx) error {
		var config scheduler.KeywordsConfig
		if err := c.BodyParser(&config); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}
		if err := scheduler.SaveKeywordsConfig(&config); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(config)
	})

	api.Post("/scheduler/keywords/refresh", func(c *fiber.Ctx) error {
		trending, err := ai.GenerateTrendingKeywords()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "AI trending keywords failed: " + err.Error()})
		}

		// Load existing config and update trending keywords
		kwConfig, err := scheduler.LoadKeywordsConfig()
		if err != nil {
			kwConfig = &scheduler.KeywordsConfig{
				StaticKeywords: scheduler.DefaultStaticKeywords(),
			}
		}
		kwConfig.TrendingKeywords = trending

		if err := scheduler.SaveKeywordsConfig(kwConfig); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to save keywords: " + err.Error()})
		}

		return c.JSON(fiber.Map{
			"trending_keywords": trending,
			"count":             len(trending),
		})
	})

	// ─── Publish Stats ───

	api.Get("/scheduler/publish-stats", func(c *fiber.Ctx) error {
		// Try YouTube API first, fallback to local history
		count := scheduler.GetPublishedCountLast24h()
		source := "local"
		ytError := ""
		if ytCount, err := ytupload.GetUploadCountLast24h(); err == nil {
			count = ytCount
			source = "youtube_api"
		} else {
			ytError = err.Error()
		}
		return c.JSON(fiber.Map{
			"published_last_24h": count,
			"limit":              scheduler.MaxPublishPer24h,
			"remaining":          scheduler.MaxPublishPer24h - count,
			"source":             source,
			"yt_error":           ytError,
		})
	})

	// ─── Multi-News Flash Feature ───

	// Generate a single flash news sentence from an article using AI.
	api.Post("/multi-news/generate-flash-text", func(c *fiber.Ctx) error {
		var payload struct {
			Title   string `json:"title"`
			Content string `json:"content"`
		}
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		prompt := fmt.Sprintf(`Kamu adalah pembuat flash news viral Indonesia. Buat SATU kalimat flash news berdasarkan berita berikut.

Judul Berita: "%s"
Konten: "%s"

ATURAN WAJIB:
- Awali dengan Pattern Interrupt: "🔴 FLASH:" atau "⚡ BREAKING:" atau "🚨 TERBARU:"
- Kalimat PADAT, TAJAM, dan PROVOKATIF (20-30 kata)
- Gunakan bahasa gaul Indonesia yang viral (lo, gak, gila, dll)
- Sertakan fakta kunci yang paling mengejutkan atau paling krusial
- Akhiri dengan "..." atau "!" untuk memberi kesan berlanjut
- JANGAN tambahkan kalimat lain, hanya satu kalimat flash

Output HANYA teks kalimatnya saja, tanpa tanda kutip, tanpa penjelasan tambahan.`, payload.Title, payload.Content)

		result, err := ai.GenerateRawText(prompt)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		// Strip any extra quotes that the model might add
		result = strings.Trim(result, `"'`)

		return c.JSON(fiber.Map{"text": result})
	})

	// Generate formal, informative news narration — TV news anchor style (MetroTV/CompasTV).
	// More structured and credible than flash text, suitable for professional voice-over.
	api.Post("/multi-news/generate-news-narration", func(c *fiber.Ctx) error {
		var payload struct {
			Title   string `json:"title"`
			Content string `json:"content"`
		}
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		prompt := fmt.Sprintf(`Kamu adalah seorang presenter berita profesional di stasiun televisi nasional Indonesia. Buat SATU narasi berita yang formal, informatif, dan kredibel berdasarkan berita berikut.

Judul Berita: "%s"
Konten: "%s"

ATURAN WAJIB:
- Gunakan bahasa Indonesia yang FORMAL, BAKU, dan PROFESIONAL — tidak ada bahasa gaul, slang, atau kata-kata informal
- Awali dengan penanda waktu atau konteks berita: "Terbaru," / "Hari ini," / "Dilaporkan," / "Berdasarkan informasi terkini,"
- Sertakan unsur 5W+1H yang paling relevan: siapa yang terlibat, apa peristiwanya, di mana, kapan, dan apa dampaknya
- Panjang narasi 30-45 kata — padat namun lengkap, cukup dibaca dalam 5-8 detik
- Nada NETRAL, INFORMATIF, dan BERIMBANG seperti anchor berita TV profesional
- TIDAK menggunakan emoji, tanda seru berlebihan, atau bahasa sensasional
- Struktur: satu kalimat utama yang lengkap dan informatif
- JANGAN menambahkan teks apapun di luar narasi beritanya

Output HANYA teks narasinya saja, langsung tanpa tanda kutip atau penjelasan.`, payload.Title, payload.Content)

		result, err := ai.GenerateRawText(prompt)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		result = strings.Trim(result, `"'`)

		return c.JSON(fiber.Map{"text": result})
	})

	// Render a single article into a 1-slide video clip (image only, no Pexels).
	api.Post("/multi-news/render-article", func(c *fiber.Ctx) error {
		var payload ffmpeg.MultiArticleRenderRequest
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		result, err := ffmpeg.RenderArticleClip(payload)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{
			"output_path": result.OutputPath,
			"duration":    result.Duration,
		})
	})

	// Concat multiple article clips with xfade transition effects into one final video.
	api.Post("/multi-news/concat-articles", func(c *fiber.Ctx) error {
		var payload ffmpeg.MultiConcatRequest
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		outputPath, err := ffmpeg.ConcatArticleVideos(payload)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{
			"output_path": outputPath,
			"filename":    filepath.Base(outputPath),
		})
	})

	// ─── Trend Dashboard ───

	api.Get("/trends/google", func(c *fiber.Ctx) error {
		geo := c.Query("geo", "ID")
		items, err := trends.FetchGoogleTrends(geo)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"data": items, "count": len(items)})
	})

	api.Get("/trends/youtube/serpapi", func(c *fiber.Ctx) error {
		geo := c.Query("geo", "ID")
		query := c.Query("q", "trending indonesia hari ini")
		items, err := trends.FetchYouTubeTrendsSerpAPI(query, geo)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"data": items, "count": len(items), "source": "serpapi_youtube"})
	})

	api.Get("/trends/youtube/official", func(c *fiber.Ctx) error {
		geo := c.Query("geo", "ID")
		items, err := trends.FetchYouTubeTrendsDataAPI(geo)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"data": items, "count": len(items), "source": "yt_data_api"})
	})

	api.Get("/trends/related", func(c *fiber.Ctx) error {
		keyword := c.Query("q", "")
		if keyword == "" {
			return c.Status(400).JSON(fiber.Map{"error": "parameter q (keyword) wajib diisi"})
		}
		items, err := trends.FetchRelatedQueries(keyword)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"data": items, "keyword": keyword})
	})

	api.Get("/trends/sync", func(c *fiber.Ctx) error {
		geo := c.Query("geo", "ID")
		ytQuery := c.Query("yt_query", "")

		// If query is the default indonesian query but geo is different, clear it to fallback to country default
		if geo != "ID" && ytQuery == "trending indonesia hari ini" {
			ytQuery = ""
		}

		// Fetch Google Trends
		googleTrends, googleErr := trends.FetchGoogleTrends(geo)
		var googleErrMsg string
		if googleErr != nil {
			googleErrMsg = googleErr.Error()
		}

		// Fetch YouTube via SerpAPI (passing geo countryCode)
		ytSerpAPI, ytSerpErr := trends.FetchYouTubeTrendsSerpAPI(ytQuery, geo)
		var ytSerpErrMsg string
		if ytSerpErr != nil {
			ytSerpErrMsg = ytSerpErr.Error()
		}

		// Fetch YouTube via Data API (official, passing geo regionCode)
		ytOfficial, ytOffErr := trends.FetchYouTubeTrendsDataAPI(geo)
		var ytOffErrMsg string
		if ytOffErr != nil {
			ytOffErrMsg = ytOffErr.Error()
		}

		// Merge YouTube results (official takes precedence)
		allYT := ytOfficial
		if len(allYT) == 0 {
			allYT = ytSerpAPI
		} else {
			allYT = append(allYT, ytSerpAPI...)
		}

		// Compute sync
		synced := trends.SyncTrends(googleTrends, allYT)

		return c.JSON(fiber.Map{
			"google_trends":    googleTrends,
			"youtube_serpapi":  ytSerpAPI,
			"youtube_official": ytOfficial,
			"synced_trends":    synced,
			"errors": fiber.Map{
				"google":          googleErrMsg,
				"youtube_serpapi": ytSerpErrMsg,
				"youtube_official": ytOffErrMsg,
			},
			"fetched_at": fmt.Sprintf("%s", fmt.Sprintf("%v", fmt.Sprintf("%s", ""))),
		})
	})

	api.Post("/duplicate-structure", func(c *fiber.Ctx) error {
		var payload struct {
			ReferenceContent string `json:"reference_content"`
			NewTopic         string `json:"new_topic"`
		}
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}
		if payload.ReferenceContent == "" || payload.NewTopic == "" {
			return c.Status(400).JSON(fiber.Map{"error": "Referensi konten dan topik baru harus diisi"})
		}

		script, err := ai.GenerateDuplicatedContent(payload.ReferenceContent, payload.NewTopic)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"data": script})
	})

	api.Post("/trends/analyze", func(c *fiber.Ctx) error {
		var payload struct {
			VideoID string `json:"video_id"`
			Title   string `json:"title"`
			Channel string `json:"channel"`
			Views   string `json:"views"`
		}
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		description := ""
		tags := ""
		apiKey := os.Getenv("GOOGLE_API_KEY")
		if apiKey != "" && payload.VideoID != "" {
			url := fmt.Sprintf("https://www.googleapis.com/youtube/v3/videos?part=snippet&id=%s&key=%s", payload.VideoID, apiKey)
			resp, err := http.Get(url)
			if err == nil && resp.StatusCode == 200 {
				var result struct {
					Items []struct {
						Snippet struct {
							Description string   `json:"description"`
							Tags        []string `json:"tags"`
						} `json:"snippet"`
					} `json:"items"`
				}
				if json.NewDecoder(resp.Body).Decode(&result) == nil && len(result.Items) > 0 {
					description = result.Items[0].Snippet.Description
					tags = strings.Join(result.Items[0].Snippet.Tags, ", ")
				}
			}
			if resp != nil {
				resp.Body.Close()
			}
		}

		analysis, err := ai.AnalyzeViralContent(payload.Title, payload.Channel, payload.Views, description, tags)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"analysis": analysis})
	})

	// ─── Social Media Video Mode ───

	// Detect platform from URL only (no download).
	// Returns { is_social_media, platform } without touching any external service.
	api.Post("/social/detect-platform", func(c *fiber.Ctx) error {
		var payload struct {
			URL string `json:"url"`
		}
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}
		if payload.URL == "" {
			return c.Status(400).JSON(fiber.Map{"error": "URL tidak boleh kosong"})
		}

		platform := socialdown.DetectPlatform(payload.URL)
		isSocial := platform != socialdown.PlatformUnknown

		return c.JSON(fiber.Map{
			"is_social_media": isSocial,
			"platform":        platform,
		})
	})

	// Accept a manually-uploaded image file for Sports Studio storyboard scenes.
	// Multipart form fields:
	//   - image  : the image file (png/jpg/jpeg)
	api.Post("/upload-image", func(c *fiber.Ctx) error {
		fileHeader, err := c.FormFile("image")
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Field 'image' wajib diisi (multipart file)"})
		}

		tempDir := filepath.Join(os.TempDir(), "flashnews_uploads")
		if err := os.MkdirAll(tempDir, 0755); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Gagal membuat direktori upload: " + err.Error()})
		}

		ext := filepath.Ext(fileHeader.Filename)
		if ext == "" {
			ext = ".png"
		}
		filename := fmt.Sprintf("upload_%s%s", uuid.New().String(), ext)
		dest := filepath.Join(tempDir, filename)

		if err := c.SaveFile(fileHeader, dest); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Gagal menyimpan file: " + err.Error()})
		}

		return c.JSON(fiber.Map{
			"image_path": dest,
			"filename":   fileHeader.Filename,
		})
	})

	// Generate AI image using Gemini Model (Imagen 3)
	api.Post("/generate-image", func(c *fiber.Ctx) error {
		var payload struct {
			Prompt         string `json:"prompt"`
			NegativePrompt string `json:"negative_prompt"`
		}
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}
		if payload.Prompt == "" {
			return c.Status(400).JSON(fiber.Map{"error": "Prompt tidak boleh kosong"})
		}

		imagePath, err := ai.GenerateImageFromPrompt(payload.Prompt, payload.NegativePrompt)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{
			"image_path": imagePath,
			"filename":   filepath.Base(imagePath),
		})
	})

	// Stream image for preview
	api.Get("/preview-image", func(c *fiber.Ctx) error {
		filePath := c.Query("path", "")
		if filePath == "" {
			return c.Status(400).JSON(fiber.Map{"error": "No path specified"})
		}

		absPath, _ := filepath.Abs(filePath)
		if !strings.HasPrefix(absPath, os.TempDir()) {
			return c.Status(403).JSON(fiber.Map{"error": "Access denied"})
		}

		if _, err := os.Stat(absPath); os.IsNotExist(err) {
			return c.Status(404).JSON(fiber.Map{"error": "File not found"})
		}

		ext := strings.ToLower(filepath.Ext(absPath))
		contentType := "image/png"
		if ext == ".jpg" || ext == ".jpeg" {
			contentType = "image/jpeg"
		} else if ext == ".webp" {
			contentType = "image/webp"
		}

		c.Set("Content-Type", contentType)
		c.Set("Content-Disposition", "inline")

		return c.SendFile(absPath)
	})

	// Accept a manually-uploaded video file for social media studio.
	// Multipart form fields:
	//   - video  : the video file (mp4/mov/webm/mkv)
	//   - platform: tiktok | instagram | youtube (optional, auto-detected if omitted)
	//   - url    : original social media URL (optional, for platform detection fallback)
	api.Post("/social/upload-video", func(c *fiber.Ctx) error {
		fileHeader, err := c.FormFile("video")
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Field 'video' wajib diisi (multipart file)"})
		}

		platform := c.FormValue("platform", "")
		if platform == "" {
			rawURL := c.FormValue("url", "")
			if rawURL != "" {
				platform = socialdown.DetectPlatform(rawURL)
			}
		}
		if platform == socialdown.PlatformUnknown || platform == "" {
			platform = "social"
		}

		result, err := socialdown.SaveUploadedVideo(fileHeader, platform)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{
			"video_path": result.VideoPath,
			"platform":   result.Platform,
			"filename":   filepath.Base(result.VideoPath),
		})
	})

	// Render a single social media slide (slide 1 or slide 3 with TTS + overlay).
	api.Post("/social/render-slide", func(c *fiber.Ctx) error {
		var payload ffmpeg.SocialSlideRequest
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		result, err := ffmpeg.RenderSocialSlide(payload)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{
			"output_path": result.OutputPath,
			"duration":    result.Duration,
		})
	})

	// Concat 3 social media slides + mix local backsound into one final video.
	api.Post("/social/concat", func(c *fiber.Ctx) error {
		var payload ffmpeg.SocialConcatRequest
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		outputPath, err := ffmpeg.ConcatSocialSlides(payload)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{
			"output_path": outputPath,
			"filename":    filepath.Base(outputPath),
		})
	})

	// Generate AI description & hashtags for social media video (YouTube Shorts).
	// Input: { title, slide1_text, slide3_text, platform }
	// Output: { description, hashtags }
	api.Post("/social/generate-description", func(c *fiber.Ctx) error {
		var payload struct {
			Title      string `json:"title"`
			Slide1Text string `json:"slide1_text"`
			Slide3Text string `json:"slide3_text"`
			Platform   string `json:"platform"`
		}
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}
		if payload.Title == "" && payload.Slide1Text == "" {
			return c.Status(400).JSON(fiber.Map{"error": "title atau slide1_text wajib diisi"})
		}

		platform := payload.Platform
		if platform == "" {
			platform = "Social Media"
		}

		result, err := ai.GenerateMetadata(
			payload.Title,
			payload.Slide1Text,
			"", // slide 2 — no narration
			payload.Slide3Text,
			"Hiburan",
			platform,
			"",
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{
			"description": result.Description,
			"hashtags":    result.Hashtags,
		})
	})
}
