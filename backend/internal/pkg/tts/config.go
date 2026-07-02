package tts

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"
)

// TTSConfig holds voice settings for all TTS providers.
// Saved to data/tts_config.json and takes priority over .env defaults.
type TTSConfig struct {
	GeminiVoice    string `json:"gemini_voice"`
	MistralVoiceID string `json:"mistral_voice_id"`
	EdgeTTSVoice   string `json:"edge_tts_voice"`
}

var (
	cachedConfig *TTSConfig
	configMu     sync.RWMutex
)

const configPath = "data/tts_config.json"

// GetConfig returns the current TTS config (from file, falling back to .env defaults).
func GetConfig() *TTSConfig {
	configMu.RLock()
	if cachedConfig != nil {
		c := *cachedConfig
		configMu.RUnlock()
		return &c
	}
	configMu.RUnlock()

	return LoadConfig()
}

// LoadConfig loads config from file, merging with .env defaults.
func LoadConfig() *TTSConfig {
	configMu.Lock()
	defer configMu.Unlock()

	// Start with defaults
	cfg := &TTSConfig{
		GeminiVoice:    "Kore",
		MistralVoiceID: os.Getenv("MISTRAL_VOICE_ID"),
		EdgeTTSVoice:   "id-ID-ArdiNeural",
	}

	// Override with saved file if exists
	data, err := os.ReadFile(configPath)
	if err == nil {
		var fileCfg TTSConfig
		if json.Unmarshal(data, &fileCfg) == nil {
			if fileCfg.GeminiVoice != "" {
				cfg.GeminiVoice = fileCfg.GeminiVoice
			}
			if fileCfg.MistralVoiceID != "" {
				cfg.MistralVoiceID = fileCfg.MistralVoiceID
			}
			if fileCfg.EdgeTTSVoice != "" {
				cfg.EdgeTTSVoice = fileCfg.EdgeTTSVoice
			}
		}
	}

	cachedConfig = cfg
	log.Printf("[TTS Config] Loaded — Gemini: %s | Mistral: %s | EdgeTTS: %s",
		cfg.GeminiVoice, cfg.MistralVoiceID, cfg.EdgeTTSVoice)
	return cfg
}

// SaveConfig saves config to file and updates the in-memory cache.
func SaveConfig(cfg *TTSConfig) error {
	configMu.Lock()
	defer configMu.Unlock()

	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return err
	}

	cachedConfig = cfg
	log.Printf("[TTS Config] Saved — Gemini: %s | Mistral: %s | EdgeTTS: %s",
		cfg.GeminiVoice, cfg.MistralVoiceID, cfg.EdgeTTSVoice)
	return nil
}
