package ai

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"flashnews-api/internal/pkg/keymanager"
	"github.com/google/uuid"
	"google.golang.org/genai"
)

// GenerateImageFromPrompt generates a 9:16 image using gemini-3.1-flash-image,
// saves it to a temporary file, and returns the absolute local path.
func GenerateImageFromPrompt(prompt string, negativePrompt string) (string, error) {
	km := getGeminiKM()
	if km.Count() == 0 {
		return "", fmt.Errorf("no Gemini API keys configured for image generation")
	}

	// We append negative prompt instructions directly to the prompt since there's no native parameter in the API
	finalPrompt := prompt
	if negativePrompt != "" {
		finalPrompt += "\n\nAvoid: " + negativePrompt
	}

	models := []string{"gemini-3.1-flash-image", "gemini-2.5-flash-image"}

	return keymanager.ExecuteWithRotation(km, func(apiKey string) (string, error) {
		var lastErr error

		for _, modelName := range models {
			ctx := context.Background()
			client, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: apiKey})
			if err != nil {
				lastErr = err
				continue
			}

			log.Printf("[GenAI-Image] Generating image using model %s...", modelName)
			resp, err := client.Models.GenerateContent(ctx, modelName, []*genai.Content{{
				Parts: []*genai.Part{{Text: finalPrompt}},
			}}, &genai.GenerateContentConfig{
				ResponseModalities: []string{"IMAGE"},
				ImageConfig: &genai.ImageConfig{
					AspectRatio: "9:16",
					ImageSize:   "1K",
				},
			})

			if err != nil {
				if keymanager.IsRateLimitError(err) {
					log.Printf("[GenAI-Image] Model %s rate limited, trying next...", modelName)
					lastErr = err
					continue
				}
				lastErr = err
				continue
			}

			if resp == nil || len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil || len(resp.Candidates[0].Content.Parts) == 0 {
				lastErr = fmt.Errorf("empty response from model %s", modelName)
				continue
			}

			// Find inline data in parts
			var imgBytes []byte
			for _, part := range resp.Candidates[0].Content.Parts {
				if part.InlineData != nil && len(part.InlineData.Data) > 0 {
					imgBytes = part.InlineData.Data
					break
				}
			}

			if len(imgBytes) == 0 {
				lastErr = fmt.Errorf("no image inline data returned by model %s", modelName)
				continue
			}

			// Create temporary directory for generated images
			tempDir := filepath.Join(os.TempDir(), "flashnews_uploads")
			if err := os.MkdirAll(tempDir, 0755); err != nil {
				return "", fmt.Errorf("failed to create output dir: %v", err)
			}

			filename := fmt.Sprintf("gen_%s.png", uuid.New().String())
			destPath := filepath.Join(tempDir, filename)

			if err := os.WriteFile(destPath, imgBytes, 0644); err != nil {
				return "", fmt.Errorf("failed to save generated image: %v", err)
			}

			log.Printf("[GenAI-Image] ✅ Success! Image saved to: %s", destPath)
			return destPath, nil
		}

		return "", fmt.Errorf("all image generation models failed: %v", lastErr)
	})
}
