package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"flashnews-api/internal/pkg/keymanager"
)

// Mistral API types
type mistralRequest struct {
	Model    string           `json:"model"`
	Messages []mistralMessage `json:"messages"`
}

type mistralMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type mistralResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

var mistralKM *keymanager.KeyManager

func getMistralKM() *keymanager.KeyManager {
	if mistralKM == nil {
		keys := os.Getenv("MISTRAL_API_KEYS")
		mistralKM = keymanager.New("Mistral", keys, 60*time.Second)
	}
	return mistralKM
}

func generateWithMistral(fullContent string, style string) (*GeneratedScript, error) {
	km := getMistralKM()
	if km.Count() == 0 {
		return nil, fmt.Errorf("no Mistral API keys configured")
	}

	prompt := getAIPrompt(fullContent, style)
	mistralModels := []string{"mistral-small-latest", "mistral-medium-latest", "mistral-large-latest"}

	return keymanager.ExecuteWithRotation(km, func(apiKey string) (*GeneratedScript, error) {
		var lastErr error

		for _, model := range mistralModels {
			reqBody := mistralRequest{
				Model: model,
				Messages: []mistralMessage{
					{Role: "user", Content: prompt},
				},
			}

			jsonBody, _ := json.Marshal(reqBody)
			req, err := http.NewRequest("POST", "https://api.mistral.ai/v1/chat/completions", bytes.NewBuffer(jsonBody))
			if err != nil {
				lastErr = err
				continue
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+apiKey)

			client := &http.Client{Timeout: 30 * time.Second}
			resp, err := client.Do(req)
			if err != nil {
				lastErr = err
				continue
			}
			defer resp.Body.Close()

			body, _ := io.ReadAll(resp.Body)

			if resp.StatusCode == 429 {
				log.Printf("[Mistral] Model %s rate limited, trying next...", model)
				lastErr = fmt.Errorf("429 rate limit")
				continue
			}

			if resp.StatusCode != 200 {
				lastErr = fmt.Errorf("mistral API error [%d]: %s", resp.StatusCode, string(body))
				continue
			}

			var mistralResp mistralResponse
			if err := json.Unmarshal(body, &mistralResp); err != nil {
				lastErr = err
				continue
			}

			if len(mistralResp.Choices) == 0 {
				lastErr = fmt.Errorf("no choices in mistral response")
				continue
			}

			result, err := parseScriptJSON(mistralResp.Choices[0].Message.Content)
			if err != nil {
				lastErr = err
				continue
			}

			log.Printf("[Mistral] ✅ Success with model %s, key ...%s", model, apiKey[max(0, len(apiKey)-6):])
			return result, nil
		}

		return nil, fmt.Errorf("429 all Mistral models failed: %v", lastErr)
	})
}

// generateMetadataWithMistral generates metadata using Mistral
func generateMetadataWithMistral(prompt string) (*MetadataResult, error) {
	km := getMistralKM()
	if km.Count() == 0 {
		return nil, fmt.Errorf("no Mistral API keys configured")
	}

	mistralModels := []string{"mistral-small-latest", "mistral-medium-latest"}

	return keymanager.ExecuteWithRotation(km, func(apiKey string) (*MetadataResult, error) {
		var lastErr error

		for _, model := range mistralModels {
			reqBody := mistralRequest{
				Model: model,
				Messages: []mistralMessage{
					{Role: "user", Content: prompt},
				},
			}

			jsonBody, _ := json.Marshal(reqBody)
			req, err := http.NewRequest("POST", "https://api.mistral.ai/v1/chat/completions", bytes.NewBuffer(jsonBody))
			if err != nil {
				lastErr = err
				continue
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+apiKey)

			client := &http.Client{Timeout: 30 * time.Second}
			resp, err := client.Do(req)
			if err != nil {
				lastErr = err
				continue
			}
			defer resp.Body.Close()

			body, _ := io.ReadAll(resp.Body)

			if resp.StatusCode == 429 || resp.StatusCode != 200 {
				lastErr = fmt.Errorf("mistral error [%d]: %s", resp.StatusCode, string(body))
				continue
			}

			var mistralResp mistralResponse
			if err := json.Unmarshal(body, &mistralResp); err != nil {
				lastErr = err
				continue
			}

			if len(mistralResp.Choices) == 0 {
				lastErr = fmt.Errorf("no choices")
				continue
			}

			text := strings.TrimSpace(mistralResp.Choices[0].Message.Content)
			text = stripCodeFences(text)

			var result MetadataResult
			if err := json.Unmarshal([]byte(text), &result); err != nil {
				lastErr = err
				continue
			}

			log.Printf("[Mistral] ✅ Metadata generated with model %s", model)
			return &result, nil
		}

		return nil, fmt.Errorf("429 all Mistral models failed for metadata: %v", lastErr)
	})
}
