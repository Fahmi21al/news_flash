package tts

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"flashnews-api/internal/pkg/keymanager"
)

var mistralKM *keymanager.KeyManager

func getMistralKM() *keymanager.KeyManager {
	if mistralKM == nil {
		keys := os.Getenv("MISTRAL_API_KEYS")
		mistralKM = keymanager.New("MistralTTS", keys, 60*time.Second)
	}
	return mistralKM
}

type mistralSpeechRequest struct {
	Model          string `json:"model"`
	Input          string `json:"input"`
	Voice          string `json:"voice,omitempty"`      // saved voice_id dari Mistral Voices API
	RefAudio       string `json:"ref_audio,omitempty"`  // base64 audio untuk voice cloning (opsional)
	ResponseFormat string `json:"response_format"`
}

type mistralSpeechResponse struct {
	AudioData string `json:"audio_data"`
}

// generateWithMistral calls Mistral Voxtral TTS REST API.
// Voice ID dibaca dari TTS config (Settings UI) atau MISTRAL_VOICE_ID env var.
// Jika tidak dikonfigurasi, langsung skip agar cascade lanjut ke OpenAI.
func generateWithMistral(text string) (string, error) {
	voiceID := GetConfig().MistralVoiceID
	if voiceID == "" {
		return "", fmt.Errorf("Mistral TTS: MISTRAL_VOICE_ID belum dikonfigurasi, skip")
	}

	km := getMistralKM()
	if km.Count() == 0 {
		return "", fmt.Errorf("Mistral TTS: tidak ada API key dikonfigurasi, skip")
	}

	return keymanager.ExecuteWithRotation(km, func(apiKey string) (string, error) {
		reqBody := mistralSpeechRequest{
			Model:          "voxtral-mini-tts-2603",
			Input:          text,
			Voice:          voiceID,
			ResponseFormat: "mp3",
		}

		body, err := json.Marshal(reqBody)
		if err != nil {
			return "", err
		}

		req, err := http.NewRequest("POST", "https://api.mistral.ai/v1/audio/speech", bytes.NewReader(body))
		if err != nil {
			return "", err
		}
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{Timeout: 60 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()

		respBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", err
		}

		if resp.StatusCode == 429 {
			return "", fmt.Errorf("429 rate limit from Mistral TTS")
		}
		if resp.StatusCode != 200 {
			return "", fmt.Errorf("Mistral TTS error %d: %s", resp.StatusCode, string(respBytes))
		}

		// Mistral returns JSON with audio_data as base64 string
		var speechResp mistralSpeechResponse
		if err := json.Unmarshal(respBytes, &speechResp); err == nil && speechResp.AudioData != "" {
			log.Printf("[TTS] ✅ Mistral Voxtral audio generated, key ...%s (%d chars b64)",
				apiKey[max(0, len(apiKey)-6):], len(speechResp.AudioData))
			return speechResp.AudioData, nil
		}

		// Fallback: raw binary response
		b64 := base64.StdEncoding.EncodeToString(respBytes)
		log.Printf("[TTS] ✅ Mistral Voxtral audio generated (raw), key ...%s (%d bytes)",
			apiKey[max(0, len(apiKey)-6):], len(respBytes))
		return b64, nil
	})
}
