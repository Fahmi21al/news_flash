package tts

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// MistralVoice represents a preset voice from Mistral's voices API.
type MistralVoice struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Gender    string   `json:"gender"`
	Languages []string `json:"languages"`
	Tags      []string `json:"tags"`
}

type mistralVoiceListResponse struct {
	Items []MistralVoice `json:"items"`
	Total int            `json:"total"`
}

// ListMistralVoices fetches preset voices from Mistral API.
func ListMistralVoices() ([]MistralVoice, error) {
	keys := os.Getenv("MISTRAL_API_KEYS")
	if keys == "" {
		return nil, fmt.Errorf("MISTRAL_API_KEYS tidak dikonfigurasi")
	}

	// Use first key for listing
	apiKey := ""
	for _, k := range splitKeys(keys) {
		if k != "" {
			apiKey = k
			break
		}
	}
	if apiKey == "" {
		return nil, fmt.Errorf("tidak ada Mistral API key yang valid")
	}

	var allVoices []MistralVoice
	page := 1
	for {
		url := fmt.Sprintf("https://api.mistral.ai/v1/audio/voices?page=%d&page_size=50", page)
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{Timeout: 15 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("Mistral API error %d: %s", resp.StatusCode, string(body))
		}

		var result mistralVoiceListResponse
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, err
		}

		allVoices = append(allVoices, result.Items...)
		if len(allVoices) >= result.Total || len(result.Items) == 0 {
			break
		}
		page++
	}

	// Deduplicate by ID
	seen := map[string]bool{}
	unique := []MistralVoice{}
	for _, v := range allVoices {
		if !seen[v.ID] {
			seen[v.ID] = true
			unique = append(unique, v)
		}
	}

	return unique, nil
}

func splitKeys(s string) []string {
	var result []string
	current := ""
	for _, c := range s {
		if c == ',' {
			result = append(result, current)
			current = ""
		} else {
			current += string(c)
		}
	}
	result = append(result, current)
	return result
}
