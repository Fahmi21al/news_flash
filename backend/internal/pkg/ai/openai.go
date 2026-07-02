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

// OpenAI API types
type openaiRequest struct {
	Model    string          `json:"model"`
	Messages []openaiMessage `json:"messages"`
}

type openaiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openaiResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

var openaiKM *keymanager.KeyManager

func getOpenAIKM() *keymanager.KeyManager {
	if openaiKM == nil {
		keys := os.Getenv("OPENAI_API_KEYS")
		openaiKM = keymanager.New("OpenAI", keys, 60*time.Second)
	}
	return openaiKM
}

func generateWithOpenAI(fullContent string, style string) (*GeneratedScript, error) {
	km := getOpenAIKM()
	if km.Count() == 0 {
		return nil, fmt.Errorf("no OpenAI API keys configured")
	}

	prompt := getAIPrompt(fullContent, style)
	openaiModels := []string{"gpt-4o-mini", "gpt-3.5-turbo"}

	return keymanager.ExecuteWithRotation(km, func(apiKey string) (*GeneratedScript, error) {
		var lastErr error

		for _, model := range openaiModels {
			reqBody := openaiRequest{
				Model: model,
				Messages: []openaiMessage{
					{Role: "user", Content: prompt},
				},
			}

			jsonBody, _ := json.Marshal(reqBody)
			req, err := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(jsonBody))
			if err != nil {
				lastErr = err
				continue
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+apiKey)

			client := &http.Client{Timeout: 45 * time.Second}
			resp, err := client.Do(req)
			if err != nil {
				lastErr = err
				continue
			}
			defer resp.Body.Close()

			body, _ := io.ReadAll(resp.Body)

			if resp.StatusCode == 429 {
				log.Printf("[OpenAI] Model %s rate limited, trying next...", model)
				lastErr = fmt.Errorf("429 rate limit")
				continue
			}

			if resp.StatusCode != 200 {
				lastErr = fmt.Errorf("openai API error [%d]: %s", resp.StatusCode, string(body))
				continue
			}

			var oaiResp openaiResponse
			if err := json.Unmarshal(body, &oaiResp); err != nil {
				lastErr = err
				continue
			}

			if oaiResp.Error != nil {
				lastErr = fmt.Errorf("openai error: %s", oaiResp.Error.Message)
				continue
			}

			if len(oaiResp.Choices) == 0 {
				lastErr = fmt.Errorf("no choices in openai response")
				continue
			}

			result, err := parseScriptJSON(oaiResp.Choices[0].Message.Content)
			if err != nil {
				lastErr = err
				continue
			}

			log.Printf("[OpenAI] ✅ Success with model %s, key ...%s", model, apiKey[max(0, len(apiKey)-6):])
			return result, nil
		}

		return nil, fmt.Errorf("429 all OpenAI models failed: %v", lastErr)
	})
}

// generateMetadataWithOpenAI generates metadata using OpenAI
func generateMetadataWithOpenAI(prompt string) (*MetadataResult, error) {
	km := getOpenAIKM()
	if km.Count() == 0 {
		return nil, fmt.Errorf("no OpenAI API keys configured")
	}

	openaiModels := []string{"gpt-4o-mini", "gpt-3.5-turbo"}

	return keymanager.ExecuteWithRotation(km, func(apiKey string) (*MetadataResult, error) {
		var lastErr error

		for _, model := range openaiModels {
			reqBody := openaiRequest{
				Model: model,
				Messages: []openaiMessage{
					{Role: "user", Content: prompt},
				},
			}

			jsonBody, _ := json.Marshal(reqBody)
			req, err := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(jsonBody))
			if err != nil {
				lastErr = err
				continue
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+apiKey)

			client := &http.Client{Timeout: 45 * time.Second}
			resp, err := client.Do(req)
			if err != nil {
				lastErr = err
				continue
			}
			defer resp.Body.Close()

			body, _ := io.ReadAll(resp.Body)

			if resp.StatusCode == 429 || resp.StatusCode != 200 {
				lastErr = fmt.Errorf("openai error [%d]: %s", resp.StatusCode, string(body))
				continue
			}

			var oaiResp openaiResponse
			if err := json.Unmarshal(body, &oaiResp); err != nil {
				lastErr = err
				continue
			}

			if len(oaiResp.Choices) == 0 {
				lastErr = fmt.Errorf("no choices")
				continue
			}

			text := strings.TrimSpace(oaiResp.Choices[0].Message.Content)
			text = stripCodeFences(text)

			var result MetadataResult
			if err := json.Unmarshal([]byte(text), &result); err != nil {
				lastErr = err
				continue
			}

			log.Printf("[OpenAI] ✅ Metadata generated with model %s", model)
			return &result, nil
		}

		return nil, fmt.Errorf("429 all OpenAI models failed for metadata: %v", lastErr)
	})
}
