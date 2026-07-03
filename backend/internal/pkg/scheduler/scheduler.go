package scheduler

import (
	"encoding/base64"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"flashnews-api/internal/pkg/ai"
	"flashnews-api/internal/pkg/ffmpeg"
	"flashnews-api/internal/pkg/scraper"
	"flashnews-api/internal/pkg/tts"
	ytupload "flashnews-api/internal/pkg/youtube"
)

// keywordTranslationMap maps common Indonesian news keywords to English
// for better Pexels API search results
var keywordTranslationMap = map[string]string{
	// Bencana alam
	"banjir":        "flood",
	"gempa":         "earthquake",
	"tsunami":       "tsunami",
	"longsor":       "landslide",
	"kebakaran":     "fire",
	"bencana":       "disaster",
	"erupsi":        "volcano eruption",
	"gunung":        "volcano mountain",
	"badai":         "storm",
	"kekeringan":    "drought",
	// Kriminal & hukum
	"korupsi":       "corruption",
	"kpk":           "anti corruption",
	"penangkapan":   "arrest police",
	"ditangkap":     "arrest",
	"tertangkap":    "caught arrested",
	"pembunuhan":    "crime murder",
	"terorisme":     "terrorism",
	"perampokan":    "robbery",
	"penipuan":      "fraud scam",
	"ledakan":       "explosion",
	"penembakan":    "shooting",
	"skandal":       "scandal",
	// Politik & pemerintahan
	"pilkada":       "election voting",
	"pemilu":        "election",
	"sidang":        "court hearing",
	"hukuman":       "sentence verdict",
	"pemerintah":    "government",
	"presiden":      "president",
	"demo":          "protest demonstration",
	// Ekonomi
	"inflasi":       "inflation economy",
	"bbm":           "fuel gas price",
	"ekonomi":       "economy business",
	"pasar":         "market stock",
	// Kecelakaan & kesehatan
	"kecelakaan":    "accident crash",
	"tewas":         "death tragedy",
	"meninggal":     "death funeral",
	"evakuasi":      "rescue evacuation",
	"darurat":       "emergency",
	// Umum
	"viral":         "viral trending",
	"kriminal":      "crime criminal",
	"nasional":      "indonesia news",
	"teknologi":     "technology",
	"olahraga":      "sports",
	"hiburan":       "entertainment",
	"internasional": "international world news",
	"politik":       "politics government",
}

// translateKeywordToEnglish converts an Indonesian keyword to English for Pexels search.
// Falls back to the original keyword if no translation is found.
func translateKeywordToEnglish(keyword string) string {
	kl := strings.ToLower(strings.TrimSpace(keyword))
	if en, ok := keywordTranslationMap[kl]; ok {
		return en
	}
	// Partial match: check if any map key is contained within the keyword
	for id, en := range keywordTranslationMap {
		if strings.Contains(kl, id) {
			return en
		}
	}
	// Fallback: return original (might already be in English or unknown)
	return keyword
}

// TranslateTitleForVideoSearch converts a news title to a suitable English search query for stock videos using AI.
func TranslateTitleForVideoSearch(title string) string {
	prompt := fmt.Sprintf(`Translate this Indonesian news title into a simple, concise English search term or phrase (1-3 words) suitable for searching stock videos (such as on Pexels).
Focus on the main visual subject (e.g. floods, police, demonstration, fire, technology, money, office).
Output ONLY the English phrase, lowercase, without quotes, punctuation, or any extra explanation.

Indonesian Title: "%s"`, title)

	englishQuery, err := ai.GenerateRawText(prompt)
	if err != nil {
		log.Printf("[Scheduler] ⚠️ AI translation failed for title: %v (falling back to generic translation)", err)
		return ""
	}

	cleanedQuery := strings.TrimSpace(strings.ToLower(englishQuery))
	cleanedQuery = strings.Trim(cleanedQuery, `".'!,?`)
	return cleanedQuery
}

// Maximum videos that can be published in 24 hours
const MaxPublishPer24h = 10

// Scheduler runs the automated video pipeline on configured schedules
type Scheduler struct {
	mu              sync.RWMutex
	running         bool
	stopChan        chan struct{}
	processing      bool   // true when a job is actively running
	lastCheck       string // last check timestamp (HH:MM:SS)
	lastFiredMinute string // last minute that triggered a schedule (HH:MM) — bug fix guard
	nextRun         string
}

// StatusInfo holds current scheduler status for the API
type StatusInfo struct {
	Running         bool   `json:"running"`
	Processing      bool   `json:"processing"`
	NextRun         string `json:"next_run"`
	LastCheck       string `json:"last_check"`
	PublishedToday  int    `json:"published_today"`
	PublishLimit    int    `json:"publish_limit"`
}

var instance *Scheduler
var once sync.Once

// GetInstance returns the singleton Scheduler
func GetInstance() *Scheduler {
	once.Do(func() {
		instance = &Scheduler{
			stopChan: make(chan struct{}),
		}
	})
	return instance
}

// Start begins the scheduler loop (called on server startup)
func (s *Scheduler) Start() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.stopChan = make(chan struct{})
	s.mu.Unlock()

	log.Println("[Scheduler] ✅ Started — checking every 30 seconds")
	go s.loop()
}

// Stop gracefully stops the scheduler
func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return
	}
	s.running = false
	close(s.stopChan)
	log.Println("[Scheduler] 🛑 Stopped")
}

// GetStatus returns the current scheduler status
func (s *Scheduler) GetStatus() StatusInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Try YouTube API first, fallback to local history
	published := GetPublishedCountLast24h()
	if ytCount, err := ytupload.GetUploadCountLast24h(); err == nil {
		published = ytCount
	}

	return StatusInfo{
		Running:        s.running,
		Processing:     s.processing,
		NextRun:        s.nextRun,
		LastCheck:      s.lastCheck,
		PublishedToday: published,
		PublishLimit:   MaxPublishPer24h,
	}
}

// loop is the main scheduler goroutine
func (s *Scheduler) loop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// Initial check
	s.checkAndRun()

	for {
		select {
		case <-ticker.C:
			s.checkAndRun()
		case <-s.stopChan:
			return
		}
	}
}

// checkAndRun checks if any schedule matches the current minute and runs it
func (s *Scheduler) checkAndRun() {
	now := time.Now()
	currentTime := now.Format("15:04")

	s.mu.Lock()
	s.lastCheck = now.Format("15:04:05")

	// ✅ BUG FIX: previously compared lastCheck (HH:MM:SS) with currentTime (HH:MM)
	// which NEVER matched. Now use a separate lastFiredMinute field in HH:MM format.
	if s.lastFiredMinute == currentTime {
		s.mu.Unlock()
		log.Printf("[Scheduler] ⏭️  Minute %s already checked — skipping", currentTime)
		return
	}
	s.mu.Unlock()

	config, err := LoadConfig()
	if err != nil {
		log.Printf("[Scheduler] ❌ Failed to load config: %v", err)
		return
	}

	// Calculate next run time
	s.calculateNextRun(config, now)

	// Find matching schedules
	triggered := 0
	for _, schedule := range config.Schedules {
		if !schedule.Enabled {
			continue
		}
		if schedule.Time == currentTime {
			log.Printf("[Scheduler] ⏰ Schedule triggered at %s — %d video(s) queued", schedule.Time, len(schedule.Videos))
			// Mark minute as fired BEFORE goroutine starts to prevent re-triggers
			s.mu.Lock()
			s.lastFiredMinute = currentTime
			s.mu.Unlock()
			go s.executeSchedule(schedule)
			triggered++
		}
	}

	if triggered == 0 {
		log.Printf("[Scheduler] 🔍 %s — no schedules matched (next: %s)", currentTime, s.nextRun)
	}
}

// calculateNextRun determines the next scheduled run time
func (s *Scheduler) calculateNextRun(config *SchedulerConfig, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	currentMinutes := now.Hour()*60 + now.Minute()
	nextMinutes := 24 * 60 // Start with next day
	nextTime := ""

	for _, sched := range config.Schedules {
		if !sched.Enabled {
			continue
		}
		parts := strings.Split(sched.Time, ":")
		if len(parts) != 2 {
			continue
		}
		var h, m int
		fmt.Sscanf(parts[0], "%d", &h)
		fmt.Sscanf(parts[1], "%d", &m)
		schedMinutes := h*60 + m

		if schedMinutes > currentMinutes && schedMinutes < nextMinutes {
			nextMinutes = schedMinutes
			nextTime = sched.Time
		}
	}

	if nextTime == "" {
		// Next run is tomorrow — find earliest
		for _, sched := range config.Schedules {
			if !sched.Enabled {
				continue
			}
			parts := strings.Split(sched.Time, ":")
			if len(parts) != 2 {
				continue
			}
			var h, m int
			fmt.Sscanf(parts[0], "%d", &h)
			fmt.Sscanf(parts[1], "%d", &m)
			schedMinutes := h*60 + m
			if nextTime == "" || schedMinutes < nextMinutes {
				nextMinutes = schedMinutes
				nextTime = sched.Time + " (besok)"
			}
		}
	}

	s.nextRun = nextTime
}

// executeSchedule processes all videos in a schedule entry
func (s *Scheduler) executeSchedule(schedule ScheduleEntry) {
	s.mu.Lock()
	s.processing = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.processing = false
		s.mu.Unlock()
	}()

	log.Printf("[Scheduler] ═══════════════════════════════════════")
	log.Printf("[Scheduler] 🚀 Starting schedule %s (%d videos)", schedule.Time, len(schedule.Videos))
	log.Printf("[Scheduler] ═══════════════════════════════════════")

	for i, videoConfig := range schedule.Videos {
		log.Printf("[Scheduler] ─────────────────────────────────────────")
		log.Printf("[Scheduler] 📹 Video %d/%d: source=%s category=%s",
			i+1, len(schedule.Videos), videoConfig.Source, videoConfig.Category)

		err := s.processOneVideo(schedule, i, videoConfig)
		if err != nil {
			log.Printf("[Scheduler] ❌ Video %d/%d FAILED: %v", i+1, len(schedule.Videos), err)
		} else {
			log.Printf("[Scheduler] ✅ Video %d/%d DONE", i+1, len(schedule.Videos))
		}

		// Small delay between videos to avoid rate limits
		if i < len(schedule.Videos)-1 {
			log.Printf("[Scheduler] ⏳ Waiting 10s before next video...")
			time.Sleep(10 * time.Second)
		}
	}

	log.Printf("[Scheduler] ═══════════════════════════════════════")
	log.Printf("[Scheduler] 🏁 Schedule %s completed", schedule.Time)
	log.Printf("[Scheduler] ═══════════════════════════════════════")
}

// RunNow manually triggers a schedule (for testing)
func (s *Scheduler) RunNow(scheduleID string) error {
	config, err := LoadConfig()
	if err != nil {
		return err
	}

	for _, sched := range config.Schedules {
		if sched.ID == scheduleID {
			log.Printf("[Scheduler] ▶️  RunNow triggered for schedule %s (%s)", scheduleID, sched.Time)
			go s.executeSchedule(sched)
			return nil
		}
	}

	return fmt.Errorf("schedule %s not found", scheduleID)
}

// processOneVideo runs the full pipeline for one video
func (s *Scheduler) processOneVideo(schedule ScheduleEntry, videoIdx int, config VideoConfig) error {
	source := config.Source
	category := config.Category
	startTime := time.Now()
	tag := fmt.Sprintf("[Scheduler][V%d]", videoIdx+1)

	// ── Step 0: Check 24h publish limit (YouTube API → local fallback) ───
	publishedCount := GetPublishedCountLast24h()
	countSource := "local history"
	if ytCount, err := ytupload.GetUploadCountLast24h(); err == nil {
		publishedCount = ytCount
		countSource = "YouTube API"
	} else {
		log.Printf("%s ⚠️  YouTube API count failed (%v), using local history", tag, err)
	}
	log.Printf("%s 📊 24h publish count (%s): %d/%d", tag, countSource, publishedCount, MaxPublishPer24h)
	if publishedCount >= MaxPublishPer24h {
		reason := fmt.Sprintf("24h publish limit reached (%d/%d via %s) — skipping", publishedCount, MaxPublishPer24h, countSource)
		log.Printf("%s 🚫 %s", tag, reason)
		LogResultFull(HistoryEntry{
			ScheduleID: schedule.ID,
			Time:       schedule.Time,
			VideoIndex: videoIdx,
			Source:     source,
			Category:   category,
			Status:     "failed",
			Error:      reason,
		})
		return fmt.Errorf("%s", reason)
	}

	// ── Step 1: Load keywords ─────────────────────────────────────────────
	log.Printf("%s 🔑 Step 1: Loading priority keywords...", tag)
	keywords := GetAllKeywords()
	log.Printf("%s 🔑 %d keywords loaded: %s...", tag, len(keywords), strings.Join(keywords[:min(5, len(keywords))], ", "))

	// ── Step 2: Scrape news ───────────────────────────────────────────────
	log.Printf("%s 📰 Step 2: Scraping news from %s / %s...", tag, source, category)
	articles, err := scraper.ScrapeTrendingNews(source, category)
	if err != nil || len(articles) == 0 {
		errMsg := "no articles found"
		if err != nil {
			errMsg = err.Error()
		}
		log.Printf("%s ❌ Scrape failed: %s", tag, errMsg)
		LogResultFull(HistoryEntry{
			ScheduleID: schedule.ID,
			Time:       schedule.Time,
			VideoIndex: videoIdx,
			Source:     source,
			Category:   category,
			Status:     "failed",
			Error:      "scrape: " + errMsg,
		})
		return fmt.Errorf("scrape failed: %s", errMsg)
	}
	log.Printf("%s ✅ Scraped %d articles", tag, len(articles))

	// ── Step 3: Prioritize by keywords ────────────────────────────────────
	log.Printf("%s 🎯 Step 3: Prioritizing articles by keywords...", tag)
	prioritized, matchedKeywords := scraper.PrioritizeByKeywords(articles, keywords)

	// Pick best article (with image preferred among top-priority)
	var article scraper.NewsItem
	var matchedKeyword string
	foundWithImage := false

	for i, a := range prioritized {
		if a.ImageURL != "" {
			article = a
			matchedKeyword = matchedKeywords[i]
			foundWithImage = true
			break
		}
	}
	if !foundWithImage {
		article = prioritized[0]
		matchedKeyword = matchedKeywords[0]
	}

	if matchedKeyword != "" {
		log.Printf("%s 🎯 Selected article (keyword match: \"%s\"): %s", tag, matchedKeyword, article.Title)
	} else {
		log.Printf("%s 📰 Selected article (no keyword match): %s", tag, article.Title)
	}

	// ── Step 4: Duplicate check ───────────────────────────────────────────
	log.Printf("%s 🔍 Step 4: Checking for duplicate article...", tag)
	if IsDuplicateArticle(article.Title, article.URL) {
		reason := fmt.Sprintf("duplicate article already published: \"%s\" (%s)", article.Title, article.URL)
		log.Printf("%s 🚫 %s", tag, reason)
		// Try to find next non-duplicate article
		foundAlternative := false
		for i := 1; i < len(prioritized); i++ {
			if !IsDuplicateArticle(prioritized[i].Title, prioritized[i].URL) {
				article = prioritized[i]
				matchedKeyword = matchedKeywords[i]
				log.Printf("%s ♻️  Switched to alternative: %s", tag, article.Title)
				foundAlternative = true
				break
			}
		}
		if !foundAlternative {
			LogResultFull(HistoryEntry{
				ScheduleID:    schedule.ID,
				Time:          schedule.Time,
				VideoIndex:    videoIdx,
				Source:        source,
				Category:      category,
				Title:         article.Title,
				OriginalTitle: article.Title,
				Status:        "failed",
				Error:         reason,
			})
			return fmt.Errorf("%s", reason)
		}
	} else {
		log.Printf("%s ✅ No duplicate found — proceeding", tag)
	}

	// ── Step 5: Generate AI script ────────────────────────────────────────
	log.Printf("%s 🤖 Step 5: Generating AI script for: \"%s\"", tag, article.Title)
	fullContent := article.Title + "\n\n" + article.Description
	if article.Content != "" {
		fullContent += "\n\n" + article.Content
	}
	// Use per-video script style (default: informal/viral)
	scriptStyle := config.ScriptStyle
	if scriptStyle == "" {
		scriptStyle = "informal"
	}
	log.Printf("%s 🎭 Script style: %s", tag, scriptStyle)
	script, err := ai.GenerateNewsScript(fullContent, scriptStyle)
	if err != nil {
		log.Printf("%s ❌ AI script failed: %v", tag, err)
		LogResultFull(HistoryEntry{
			ScheduleID:     schedule.ID,
			Time:           schedule.Time,
			VideoIndex:     videoIdx,
			Source:         source,
			Category:       category,
			Title:          article.Title,
			OriginalTitle:  article.Title,
			ArticleURL:     article.URL,
			MatchedKeyword: matchedKeyword,
			Status:         "failed",
			Error:          "AI script: " + err.Error(),
		})
		return fmt.Errorf("AI script failed: %v", err)
	}
	log.Printf("%s ✅ Script generated — title: \"%s\"", tag, script.Title)
	log.Printf("%s    Slide1: %s", tag, script.Slide1Text[:min(60, len(script.Slide1Text))]+"...")
	log.Printf("%s    Slide2: %s", tag, script.Slide2Text[:min(60, len(script.Slide2Text))]+"...")
	log.Printf("%s    Slide3: %s", tag, script.Slide3Text[:min(60, len(script.Slide3Text))]+"...")

	// ── Step 6: Generate TTS for each slide ───────────────────────────────
	log.Printf("%s 🎙️  Step 6: Generating TTS for 3 slides...", tag)
	slideTexts := []string{script.Slide1Text, script.Slide2Text, script.Slide3Text}
	var slides []ffmpeg.SlideData

	// Determine Pexels search query: translate and clean the article title for Pexels search.
	log.Printf("%s 🖼️  Pexels query source: article title \"%s\"", tag, article.Title)
	pexelsQuery := TranslateTitleForVideoSearch(article.Title)
	if pexelsQuery == "" {
		// Fallback to previous category/keyword logic if AI translation failed
		pexelsQueryRaw := category
		if matchedKeyword != "" {
			pexelsQueryRaw = matchedKeyword
		}
		pexelsQuery = translateKeywordToEnglish(pexelsQueryRaw)
		log.Printf("%s ⚠️  Using fallback query: \"%s\"", tag, pexelsQuery)
	} else {
		log.Printf("%s 🌐 AI translated article title to English search query: \"%s\"", tag, pexelsQuery)
	}

	// Load used video URLs from history and track choices in this short
	usedVideos := GetUsedVideoURLs()
	chosenInThisShort := make(map[string]bool)

	for si, text := range slideTexts {
		log.Printf("%s 🎙️  TTS slide %d/%d...", tag, si+1, len(slideTexts))

		// Slide 3 gets subscribe/like/share CTA appended to the voice
		ttsText := text
		if si == 2 {
			ttsText = text + " Jangan lupa subscribe, like, dan share video ini ya!"
		}

		audioB64, err := tts.GenerateAudio(ttsText, "id-ID-Wavenet-B", 1.0)
		if err != nil {
			log.Printf("%s ⚠️  TTS warning slide %d: %v (continuing with empty audio)", tag, si+1, err)
			audioB64 = ""
		} else {
			log.Printf("%s ✅ TTS slide %d generated", tag, si+1)
		}

		slide := ffmpeg.SlideData{
			Text:        text,
			AudioBase64: audioB64,
			Duration:    5.0,
		}

		// Slide 1: use article image if available, else Pexels
		if si == 0 && article.ImageURL != "" {
			slide.ImageURL = article.ImageURL
			log.Printf("%s 🖼️  Slide 1: using article image: %s", tag, article.ImageURL[:min(60, len(article.ImageURL))])
		} else {
			// Slides 2 & 3: search Pexels Videos using English keyword
			log.Printf("%s 🎞️  Slide %d: searching Pexels Videos for \"%s\"...", tag, si+1, pexelsQuery)
			pexelsResp, perr := scraper.SearchPexelsVideos(pexelsQuery, 15) // fetch 15 videos to choose from
			if perr == nil && pexelsResp != nil && len(pexelsResp.Videos) > 0 {
				var selectedVideoURL string
				
				// Try to find a video that has not been used in previous successful shorts, and not chosen in this short
				foundUnused := false
				for _, video := range pexelsResp.Videos {
					// Get video link (HD preferred)
					var link string
					for _, vf := range video.VideoFiles {
						if vf.Quality == "hd" {
							link = vf.Link
							break
						}
					}
					if link == "" && len(video.VideoFiles) > 0 {
						link = video.VideoFiles[0].Link
					}
					if link == "" {
						continue
					}
					
					// Check if this video has been used before or in this short
					if !usedVideos[link] && !chosenInThisShort[link] {
						selectedVideoURL = link
						foundUnused = true
						chosenInThisShort[link] = true
						break
					}
				}
				
				// Fallback if all videos have been used: pick one that is not chosen in this short
				if !foundUnused {
					log.Printf("%s ⚠️  All Pexels videos from search results were used before. Falling back to any unused in this short.", tag)
					for _, video := range pexelsResp.Videos {
						var link string
						for _, vf := range video.VideoFiles {
							if vf.Quality == "hd" {
								link = vf.Link
								break
							}
						}
						if link == "" && len(video.VideoFiles) > 0 {
							link = video.VideoFiles[0].Link
						}
						if link == "" {
							continue
						}
						
						if !chosenInThisShort[link] {
							selectedVideoURL = link
							chosenInThisShort[link] = true
							break
						}
					}
				}
				
				// Last fallback if we still don't have one
				if selectedVideoURL == "" && len(pexelsResp.Videos) > 0 {
					video := pexelsResp.Videos[si % len(pexelsResp.Videos)]
					for _, vf := range video.VideoFiles {
						if vf.Quality == "hd" {
							selectedVideoURL = vf.Link
							break
						}
					}
					if selectedVideoURL == "" && len(video.VideoFiles) > 0 {
						selectedVideoURL = video.VideoFiles[0].Link
					}
				}

				if selectedVideoURL != "" {
					slide.VideoURL = selectedVideoURL
					log.Printf("%s ✅ Pexels video found for slide %d: %s", tag, si+1, slide.VideoURL[:min(60, len(slide.VideoURL))])
				} else {
					log.Printf("%s ⚠️  No valid video link found in Pexels response for slide %d", tag, si+1)
				}
			} else {
				log.Printf("%s ⚠️  No Pexels video for slide %d (query: \"%s\"): %v", tag, si+1, pexelsQuery, perr)
			}
		}

		slides = append(slides, slide)
	}

	// ── Step 7: Render each slide ─────────────────────────────────────────
	log.Printf("%s 🎬 Step 7: Rendering %d slides...", tag, len(slides))
	var slidePaths []string
	for si, slide := range slides {
		log.Printf("%s 🎬 Rendering slide %d/%d...", tag, si+1, len(slides))
		result, err := ffmpeg.RenderSingleSlide(ffmpeg.SingleSlideRequest{
			Slide:      slide,
			SlideIndex: si,
			SourceName: source,
		})
		if err != nil {
			log.Printf("%s ❌ Render slide %d failed: %v", tag, si+1, err)
			LogResultFull(HistoryEntry{
				ScheduleID:     schedule.ID,
				Time:           schedule.Time,
				VideoIndex:     videoIdx,
				Source:         source,
				Category:       category,
				Title:          script.Title,
				OriginalTitle:  article.Title,
				ArticleURL:     article.URL,
				MatchedKeyword: matchedKeyword,
				Status:         "failed",
				Error:          fmt.Sprintf("render slide %d: %v", si+1, err),
			})
			return fmt.Errorf("render slide %d failed: %v", si+1, err)
		}
		log.Printf("%s ✅ Slide %d rendered: %s", tag, si+1, result.OutputPath)
		slidePaths = append(slidePaths, result.OutputPath)
	}

	// ── Step 8: Concatenate slides ────────────────────────────────────────
	log.Printf("%s 🔗 Step 8: Concatenating %d slide clips...", tag, len(slidePaths))
	finalPath, err := ffmpeg.ConcatSlides(ffmpeg.ConcatRequest{
		SlidePaths: slidePaths,
		TitleText:  script.Title,
	})
	if err != nil {
			log.Printf("%s ❌ Concat failed: %v", tag, err)
			LogResultFull(HistoryEntry{
				ScheduleID:     schedule.ID,
				Time:           schedule.Time,
				VideoIndex:     videoIdx,
				Source:         source,
				Category:       category,
				Title:          script.Title,
				OriginalTitle:  article.Title,
				ArticleURL:     article.URL,
				MatchedKeyword: matchedKeyword,
				Status:         "failed",
				Error:          "concat: " + err.Error(),
			})
			return fmt.Errorf("concat failed: %v", err)
		}
	log.Printf("%s ✅ Final video: %s", tag, finalPath)

	// ── Step 9: Generate metadata ─────────────────────────────────────────
	log.Printf("%s 🏷️  Step 9: Generating metadata...", tag)
	metadata, err := ai.GenerateMetadata(script.Title, script.Slide1Text, script.Slide2Text, script.Slide3Text, category, source, article.URL)
	title := script.Title + " 😱"
	description := ""
	hashtags := "#shorts #fyp #berita"
	if err == nil && metadata != nil {
		description = metadata.Description
		hashtags = metadata.Hashtags
		log.Printf("%s ✅ Metadata generated", tag)
	} else {
		log.Printf("%s ⚠️  Metadata failed (using fallback): %v", tag, err)
	}

	// ── Step 10: Upload to YouTube ────────────────────────────────────────
	log.Printf("%s 📤 Step 10: Uploading to YouTube...", tag)
	if !ytupload.HasToken() {
		reason := "YouTube not connected — connect via header first"
		log.Printf("%s ❌ %s", tag, reason)
		LogResultFull(HistoryEntry{
			ScheduleID:     schedule.ID,
			Time:           schedule.Time,
			VideoIndex:     videoIdx,
			Source:         source,
			Category:       category,
			Title:          title,
			OriginalTitle:  article.Title,
			ArticleURL:     article.URL,
			MatchedKeyword: matchedKeyword,
			Status:         "failed",
			Error:          reason,
		})
		return fmt.Errorf("%s", reason)
	}

	// Build full description with source attribution
	sourceAttribution := fmt.Sprintf("\n\nSumber: %s\nLink: %s", source, article.URL)
	fullDesc := title + "\n\n" + description + sourceAttribution + "\n\n" + hashtags
	uploadResult, err := ytupload.UploadVideo(ytupload.UploadRequest{
		VideoPath:   finalPath,
		Title:       title,
		Description: fullDesc,
		Tags:        hashtags,
	})
	if err != nil {
		log.Printf("%s ❌ Upload failed: %v", tag, err)
		LogResultFull(HistoryEntry{
			ScheduleID:     schedule.ID,
			Time:           schedule.Time,
			VideoIndex:     videoIdx,
			Source:         source,
			Category:       category,
			Title:          title,
			OriginalTitle:  article.Title,
			ArticleURL:     article.URL,
			MatchedKeyword: matchedKeyword,
			Status:         "failed",
			Error:          "upload: " + err.Error(),
		})
		return fmt.Errorf("upload failed: %v", err)
	}

	elapsed := time.Since(startTime).Round(time.Second)
	log.Printf("%s 🎉 Published in %s: %s", tag, elapsed, uploadResult.URL)
	ytupload.InvalidateUploadCountCache()

	// Collect used video URLs
	var usedVideoURLs []string
	for _, s := range slides {
		if s.VideoURL != "" {
			usedVideoURLs = append(usedVideoURLs, s.VideoURL)
		}
	}

	LogResultFull(HistoryEntry{
		ScheduleID:     schedule.ID,
		Time:           schedule.Time,
		VideoIndex:     videoIdx,
		Source:         source,
		Category:       category,
		Title:          title,
		OriginalTitle:  article.Title,
		ArticleURL:     article.URL,
		MatchedKeyword: matchedKeyword,
		YouTubeURL:     uploadResult.URL,
		Status:         "success",
		Duration:       elapsed.String(),
		UsedVideoURLs:  usedVideoURLs,
	})

	return nil
}

// min returns the smaller of a and b (helper for slice bounds)
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// encodeTTSAudio is a helper that converts base64 audio to the format expected by slides
func encodeTTSAudio(audioBytes []byte) string {
	return base64.StdEncoding.EncodeToString(audioBytes)
}
