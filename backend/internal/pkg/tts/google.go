package tts

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"flashnews-api/internal/pkg/keymanager"

	"google.golang.org/genai"
)

var ttsKM *keymanager.KeyManager

func getKM() *keymanager.KeyManager {
	if ttsKM == nil {
		keys := os.Getenv("GEMINI_API_KEYS")
		if keys == "" {
			keys = os.Getenv("GEMINI_API_KEY")
		}
		ttsKM = keymanager.New("TTS", keys, 60*time.Second)
	}
	return ttsKM
}

// addWavHeader converts raw PCM data (16-bit, mono, 24kHz) into a WAV file.
func addWavHeader(pcmData []byte, sampleRate int) []byte {
	if sampleRate == 0 {
		sampleRate = 24000
	}

	dataLen := len(pcmData)
	headerSize := 44
	fileSize := headerSize + dataLen

	header := make([]byte, headerSize)

	// RIFF header
	copy(header[0:4], []byte("RIFF"))
	binary.LittleEndian.PutUint32(header[4:8], uint32(fileSize-8))
	copy(header[8:12], []byte("WAVE"))

	// fmt chunk
	copy(header[12:16], []byte("fmt "))
	binary.LittleEndian.PutUint32(header[16:20], 16) // chunk size
	binary.LittleEndian.PutUint16(header[20:22], 1)  // PCM format
	binary.LittleEndian.PutUint16(header[22:24], 1)  // mono
	binary.LittleEndian.PutUint32(header[24:28], uint32(sampleRate))
	binary.LittleEndian.PutUint32(header[28:32], uint32(sampleRate*2)) // byte rate
	binary.LittleEndian.PutUint16(header[32:34], 2)                   // block align
	binary.LittleEndian.PutUint16(header[34:36], 16)                  // bits per sample

	// data chunk
	copy(header[36:40], []byte("data"))
	binary.LittleEndian.PutUint32(header[40:44], uint32(dataLen))

	wav := make([]byte, fileSize)
	copy(wav[0:headerSize], header)
	copy(wav[headerSize:], pcmData)

	return wav
}

// generateWithGemini tries Gemini TTS models with key rotation.
// Returns base64-encoded WAV audio on success.
func generateWithGemini(text string, voiceName string) (string, error) {
	km := getKM()
	if km.Count() == 0 {
		return "", fmt.Errorf("no Gemini API keys configured for TTS")
	}

	if voiceName == "" {
		voiceName = "Kore"
	}

	// Map Indonesian voice names to Gemini voice names
	voiceMap := map[string]string{
		"id-ID-Wavenet-B":  "Kore",
		"id-ID-Wavenet-A":  "Puck",
		"id-ID-Standard-B": "Charon",
	}
	if mapped, ok := voiceMap[voiceName]; ok {
		voiceName = mapped
	}

	models := []string{"gemini-2.5-flash-preview-tts", "gemini-2.0-flash-lite"}
	prompt := fmt.Sprintf("Bacakan dengan nada berita profesional seperti news anchor dalam bahasa Indonesia: %s", text)

	return keymanager.ExecuteWithRotation(km, func(apiKey string) (string, error) {
		var lastErr error

		for _, modelName := range models {
			ctx := context.Background()
			client, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: apiKey})
			if err != nil {
				lastErr = err
				continue
			}

			resp, err := client.Models.GenerateContent(ctx, modelName,
				genai.Text(prompt),
				&genai.GenerateContentConfig{
					ResponseModalities: []string{"AUDIO"},
					SpeechConfig: &genai.SpeechConfig{
						VoiceConfig: &genai.VoiceConfig{
							PrebuiltVoiceConfig: &genai.PrebuiltVoiceConfig{
								VoiceName: voiceName,
							},
						},
					},
				},
			)
			if err != nil {
				if keymanager.IsRateLimitError(err) {
					log.Printf("[TTS] Gemini model %s rate limited, trying next...", modelName)
					lastErr = err
					continue
				}
				lastErr = err
				log.Printf("[TTS] Gemini model %s error: %v", modelName, err)
				continue
			}

			if resp == nil || len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil {
				lastErr = fmt.Errorf("no content from Gemini model %s", modelName)
				continue
			}

			// Extract audio data from inline parts
			for _, part := range resp.Candidates[0].Content.Parts {
				if part.InlineData != nil && part.InlineData.Data != nil &&
					strings.HasPrefix(part.InlineData.MIMEType, "audio/") {

					pcmData := part.InlineData.Data
					wavData := addWavHeader(pcmData, 24000)
					b64 := base64.StdEncoding.EncodeToString(wavData)

					log.Printf("[TTS] ✅ Gemini audio generated, model %s, voice %s, key ...%s (%d bytes)",
						modelName, voiceName, apiKey[max(0, len(apiKey)-6):], len(wavData))

					return b64, nil
				}
			}

			lastErr = fmt.Errorf("Gemini model %s returned no audio data", modelName)
		}

		return "", fmt.Errorf("429 all Gemini TTS models failed: %v", lastErr)
	})
}

// GenerateAudio is the main entry point for TTS generation.
// It cascades through providers in order: Gemini → Mistral → Edge TTS.
func GenerateAudio(text string, voiceName string, speakingRate float64) (string, error) {
	type provider struct {
		name string
		fn   func() (string, error)
	}

	providers := []provider{
		{"Gemini", func() (string, error) { return generateWithGemini(text, voiceName) }},
		{"Mistral Voxtral", func() (string, error) { return generateWithMistral(text) }},
		{"Edge TTS", func() (string, error) { return generateWithEdgeTTS(text) }},
	}

	var lastErr error
	for i, p := range providers {
		audio, err := p.fn()
		if err == nil {
			return audio, nil
		}
		lastErr = err
		if i < len(providers)-1 {
			log.Printf("[TTS] ⚠️  %s failed (%v), falling back to %s...", p.name, err, providers[i+1].name)
		}
	}

	return "", fmt.Errorf("all TTS providers exhausted (Gemini→Mistral→EdgeTTS): %v", lastErr)
}

// ── Exported wrappers for direct provider testing (used by /tts/test-provider) ──

// GenerateWithGeminiExported exposes Gemini TTS for direct testing.
func GenerateWithGeminiExported(text, voice string) (string, error) {
	return generateWithGemini(text, voice)
}

// GenerateWithMistralExported exposes Mistral TTS for direct testing.
func GenerateWithMistralExported(text string) (string, error) {
	return generateWithMistral(text)
}

// GenerateWithEdgeTTSExported exposes Edge TTS for direct testing.
func GenerateWithEdgeTTSExported(text string) (string, error) {
	return generateWithEdgeTTS(text)
}

