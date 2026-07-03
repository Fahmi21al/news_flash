package scheduler

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// ─── Data Models ───

// VideoConfig specifies per-video settings in a scheduled slot
type VideoConfig struct {
	Source      string `json:"source"`       // e.g. "Detik.com"
	Category    string `json:"category"`     // e.g. "Nasional"
	ScriptStyle string `json:"script_style"` // "informal" (viral, default) or "formal" (TV anchor)
}

// ScheduleEntry defines a single time slot with its video configs
type ScheduleEntry struct {
	ID         string        `json:"id"`
	Time       string        `json:"time"`        // HH:MM format
	VideoCount int           `json:"video_count"` // how many videos to process at this time
	Enabled    bool          `json:"enabled"`
	Videos     []VideoConfig `json:"videos"`
}

// SchedulerConfig holds all schedule entries
type SchedulerConfig struct {
	Schedules []ScheduleEntry `json:"schedules"`
}

// HistoryEntry records a completed scheduler job
type HistoryEntry struct {
	ID             string    `json:"id"`
	ScheduleID     string    `json:"schedule_id"`
	Time           string    `json:"time"`
	VideoIndex     int       `json:"video_index"`
	Source         string    `json:"source"`
	Category       string    `json:"category"`
	Title          string    `json:"title"`
	OriginalTitle  string    `json:"original_title,omitempty"`
	ArticleURL     string    `json:"article_url,omitempty"`
	MatchedKeyword string    `json:"matched_keyword,omitempty"`
	YouTubeURL     string    `json:"youtube_url"`
	Status         string    `json:"status"` // "success", "failed"
	Error          string    `json:"error,omitempty"`
	Duration       string    `json:"duration,omitempty"`
	UsedVideoURLs  []string  `json:"used_video_urls,omitempty"`
	CompletedAt    time.Time `json:"completed_at"`
}

type SchedulerHistory struct {
	Entries []HistoryEntry `json:"entries"`
}

// ─── Keywords Config ───

// KeywordsConfig stores priority keywords for news selection
type KeywordsConfig struct {
	StaticKeywords   []string  `json:"static_keywords"`
	TrendingKeywords []string  `json:"trending_keywords"`
	UpdatedAt        time.Time `json:"updated_at"`
}

var keywordsMu sync.RWMutex

// DefaultStaticKeywords returns built-in priority keywords for Indonesian news
func DefaultStaticKeywords() []string {
	return []string{
		"korupsi", "kpk", "tertangkap", "ditangkap", "bencana",
		"longsor", "banjir", "gempa", "tsunami", "kebakaran",
		"kecelakaan", "tewas", "meninggal", "ledakan", "penembakan",
		"skandal", "viral", "darurat", "evakuasi", "penangkapan",
		"penipuan", "pembunuhan", "terorisme", "perampokan", "hukuman",
	}
}

func getKeywordsPath() string {
	return filepath.Join(".", "data", "keywords_config.json")
}

// LoadKeywordsConfig reads keywords config from disk, returns defaults if not found
func LoadKeywordsConfig() (*KeywordsConfig, error) {
	keywordsMu.RLock()
	defer keywordsMu.RUnlock()

	path := getKeywordsPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &KeywordsConfig{
				StaticKeywords:   DefaultStaticKeywords(),
				TrendingKeywords: []string{},
				UpdatedAt:        time.Now(),
			}, nil
		}
		return nil, fmt.Errorf("failed to read keywords config: %v", err)
	}

	var config KeywordsConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse keywords config: %v", err)
	}
	// Always ensure static keywords has at least the defaults
	if len(config.StaticKeywords) == 0 {
		config.StaticKeywords = DefaultStaticKeywords()
	}
	return &config, nil
}

// SaveKeywordsConfig writes keywords config to disk
func SaveKeywordsConfig(config *KeywordsConfig) error {
	keywordsMu.Lock()
	defer keywordsMu.Unlock()

	os.MkdirAll(filepath.Dir(getKeywordsPath()), 0755)
	config.UpdatedAt = time.Now()

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal keywords config: %v", err)
	}
	return os.WriteFile(getKeywordsPath(), data, 0644)
}

// GetAllKeywords returns a deduplicated merged list of static + trending keywords (lowercase)
func GetAllKeywords() []string {
	config, err := LoadKeywordsConfig()
	if err != nil {
		log.Printf("[Keywords] Failed to load keywords config, using defaults: %v", err)
		return DefaultStaticKeywords()
	}

	seen := make(map[string]bool)
	var all []string
	for _, k := range config.StaticKeywords {
		kl := strings.ToLower(strings.TrimSpace(k))
		if kl != "" && !seen[kl] {
			seen[kl] = true
			all = append(all, kl)
		}
	}
	for _, k := range config.TrendingKeywords {
		kl := strings.ToLower(strings.TrimSpace(k))
		if kl != "" && !seen[kl] {
			seen[kl] = true
			all = append(all, kl)
		}
	}
	return all
}

// ─── Duplicate & Limit Helpers ───

// normalizeTitle creates a normalized, comparable version of a news title
func normalizeTitle(title string) string {
	title = strings.ToLower(title)
	re := regexp.MustCompile(`[^a-z0-9\s]`)
	title = re.ReplaceAllString(title, "")
	fields := strings.Fields(title)
	return strings.Join(fields, " ")
}

// IsDuplicateArticle checks if an article with a similar title or same URL was published/created recently
func IsDuplicateArticle(title string, url string) bool {
	history, err := LoadHistory()
	if err != nil {
		return false
	}

	normalizedNew := normalizeTitle(title)

	for _, entry := range history.Entries {
		if entry.Status != "success" {
			continue
		}

		// 1. Check exact URL match if available
		if url != "" && entry.ArticleURL != "" && entry.ArticleURL == url {
			return true
		}

		// 2. Check original title match if available
		if entry.OriginalTitle != "" && normalizeTitle(entry.OriginalTitle) == normalizedNew {
			return true
		}

		// 3. Fallback to AI-generated final title match
		if normalizeTitle(entry.Title) == normalizedNew {
			return true
		}
	}
	return false
}

// GetPublishedCountLast24h returns the number of successfully published videos in the last 24 hours
func GetPublishedCountLast24h() int {
	history, err := LoadHistory()
	if err != nil {
		return 0
	}
	cutoff := time.Now().Add(-24 * time.Hour)
	count := 0
	for _, entry := range history.Entries {
		if entry.CompletedAt.After(cutoff) && entry.Status == "success" {
			count++
		}
	}
	return count
}

// GetUsedVideoURLs returns a map of all video URLs that have been used in successful runs in the history
func GetUsedVideoURLs() map[string]bool {
	used := make(map[string]bool)
	history, err := LoadHistory()
	if err != nil {
		return used
	}
	for _, entry := range history.Entries {
		if entry.Status == "success" {
			for _, url := range entry.UsedVideoURLs {
				if url != "" {
					used[url] = true
				}
			}
		}
	}
	return used
}

// ─── Config File Operations ───

var configMu sync.RWMutex

func getConfigPath() string {
	return filepath.Join(".", "data", "scheduler_config.json")
}

func getHistoryPath() string {
	return filepath.Join(".", "data", "scheduler_history.json")
}

// LoadConfig reads the scheduler config from disk
func LoadConfig() (*SchedulerConfig, error) {
	configMu.RLock()
	defer configMu.RUnlock()

	path := getConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// Return empty config if file doesn't exist
			return &SchedulerConfig{Schedules: []ScheduleEntry{}}, nil
		}
		return nil, fmt.Errorf("failed to read config: %v", err)
	}

	var config SchedulerConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %v", err)
	}

	return &config, nil
}

// SaveConfig writes the scheduler config to disk
func SaveConfig(config *SchedulerConfig) error {
	configMu.Lock()
	defer configMu.Unlock()

	// Ensure data directory exists
	os.MkdirAll(filepath.Dir(getConfigPath()), 0755)

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %v", err)
	}

	return os.WriteFile(getConfigPath(), data, 0644)
}

// AddSchedule adds a new schedule entry
func AddSchedule(entry ScheduleEntry) (*SchedulerConfig, error) {
	config, err := LoadConfig()
	if err != nil {
		return nil, err
	}

	if entry.ID == "" {
		entry.ID = uuid.New().String()
	}

	config.Schedules = append(config.Schedules, entry)
	if err := SaveConfig(config); err != nil {
		return nil, err
	}
	return config, nil
}

// UpdateSchedule updates an existing schedule entry by ID
func UpdateSchedule(id string, entry ScheduleEntry) (*SchedulerConfig, error) {
	config, err := LoadConfig()
	if err != nil {
		return nil, err
	}

	found := false
	for i, s := range config.Schedules {
		if s.ID == id {
			entry.ID = id
			config.Schedules[i] = entry
			found = true
			break
		}
	}

	if !found {
		return nil, fmt.Errorf("schedule %s not found", id)
	}

	if err := SaveConfig(config); err != nil {
		return nil, err
	}
	return config, nil
}

// DeleteSchedule removes a schedule entry by ID
func DeleteSchedule(id string) (*SchedulerConfig, error) {
	config, err := LoadConfig()
	if err != nil {
		return nil, err
	}

	newSchedules := make([]ScheduleEntry, 0)
	found := false
	for _, s := range config.Schedules {
		if s.ID == id {
			found = true
			continue
		}
		newSchedules = append(newSchedules, s)
	}

	if !found {
		return nil, fmt.Errorf("schedule %s not found", id)
	}

	config.Schedules = newSchedules
	if err := SaveConfig(config); err != nil {
		return nil, err
	}
	return config, nil
}

// ─── History Operations ───

// LoadHistory reads the scheduler history from disk
func LoadHistory() (*SchedulerHistory, error) {
	path := getHistoryPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &SchedulerHistory{Entries: []HistoryEntry{}}, nil
		}
		return nil, err
	}

	var history SchedulerHistory
	if err := json.Unmarshal(data, &history); err != nil {
		return nil, err
	}
	return &history, nil
}

// AppendHistory adds a new history entry and persists to disk
func AppendHistory(entry HistoryEntry) error {
	history, err := LoadHistory()
	if err != nil {
		history = &SchedulerHistory{Entries: []HistoryEntry{}}
	}

	if entry.ID == "" {
		entry.ID = uuid.New().String()
	}
	entry.CompletedAt = time.Now()

	history.Entries = append(history.Entries, entry)

	// Keep only last 200 entries
	if len(history.Entries) > 200 {
		history.Entries = history.Entries[len(history.Entries)-200:]
	}

	os.MkdirAll(filepath.Dir(getHistoryPath()), 0755)
	data, err := json.MarshalIndent(history, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(getHistoryPath(), data, 0644)
}

// GetTodayHistory returns history entries from today only
func GetTodayHistory() ([]HistoryEntry, error) {
	history, err := LoadHistory()
	if err != nil {
		return nil, err
	}

	today := time.Now().Format("2006-01-02")
	var todayEntries []HistoryEntry
	for _, e := range history.Entries {
		if e.CompletedAt.Format("2006-01-02") == today {
			todayEntries = append(todayEntries, e)
		}
	}
	return todayEntries, nil
}

// ClearHistory removes all history entries
func ClearHistory() error {
	os.MkdirAll(filepath.Dir(getHistoryPath()), 0755)
	empty := SchedulerHistory{Entries: []HistoryEntry{}}
	data, _ := json.MarshalIndent(empty, "", "  ")
	return os.WriteFile(getHistoryPath(), data, 0644)
}

// LogResult logs a scheduler job result (success or failure) — simple version
func LogResult(scheduleID, time_ string, videoIdx int, source, category, title, ytURL, status, errMsg string) {
	entry := HistoryEntry{
		ScheduleID: scheduleID,
		Time:       time_,
		VideoIndex: videoIdx,
		Source:     source,
		Category:   category,
		Title:      title,
		YouTubeURL: ytURL,
		Status:     status,
		Error:      errMsg,
	}
	if err := AppendHistory(entry); err != nil {
		log.Printf("[Scheduler] Failed to log history: %v", err)
	}
}

// LogResultFull logs a scheduler job result with all detail fields
func LogResultFull(entry HistoryEntry) {
	if err := AppendHistory(entry); err != nil {
		log.Printf("[Scheduler] Failed to log history: %v", err)
	}
}
