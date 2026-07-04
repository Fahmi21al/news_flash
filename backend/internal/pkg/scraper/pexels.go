package scraper

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
)

type PexelsVideo struct {
	ID         int    `json:"id"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Image      string `json:"image"`
	Duration   int    `json:"duration"`
	VideoFiles []struct {
		ID       int    `json:"id"`
		Quality  string `json:"quality"`
		FileType string `json:"file_type"`
		Link     string `json:"link"`
	} `json:"video_files"`
}

type PexelsResponse struct {
	Page         int           `json:"page"`
	PerPage      int           `json:"per_page"`
	TotalResults int           `json:"total_results"`
	URL          string        `json:"url"`
	Videos       []PexelsVideo `json:"videos"`
}

func SearchPexelsVideos(query string, perPage int) (*PexelsResponse, error) {
	apiKey := os.Getenv("PEXELS_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("PEXELS_API_KEY is not set")
	}

	apiURL := fmt.Sprintf("https://api.pexels.com/videos/search?query=%s&per_page=%d&orientation=portrait", url.QueryEscape(query), perPage)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pexels API error: %d", resp.StatusCode)
	}

	var result PexelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	// Filter out non-portrait videos (height > width)
	var filtered []PexelsVideo
	for _, v := range result.Videos {
		if v.Height > v.Width {
			filtered = append(filtered, v)
		}
	}
	result.Videos = filtered

	return &result, nil
}

// ─── Pexels Photos API ───

type PexelsPhoto struct {
	ID          int    `json:"id"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Photographer string `json:"photographer"`
	Src         struct {
		Original  string `json:"original"`
		Large2x   string `json:"large2x"`
		Large     string `json:"large"`
		Medium    string `json:"medium"`
		Portrait  string `json:"portrait"`
	} `json:"src"`
}

type PexelsPhotoResponse struct {
	Page         int            `json:"page"`
	PerPage      int            `json:"per_page"`
	TotalResults int            `json:"total_results"`
	Photos       []PexelsPhoto  `json:"photos"`
}

func SearchPexelsPhotos(query string, perPage int) (*PexelsPhotoResponse, error) {
	apiKey := os.Getenv("PEXELS_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("PEXELS_API_KEY is not set")
	}

	apiURL := fmt.Sprintf("https://api.pexels.com/v1/search?query=%s&per_page=%d&orientation=portrait", url.QueryEscape(query), perPage)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pexels photos API error: %d", resp.StatusCode)
	}

	var result PexelsPhotoResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ─── Pexels Audio API ───

type PexelsAudioFile struct {
	FileType string `json:"file_type"` // "audio/mpeg"
	Link     string `json:"link"`
	Quality  string `json:"quality"` // "hd" | "sd"
}

type PexelsAudio struct {
	ID         int               `json:"id"`
	Title      string            `json:"title"`
	Duration   int               `json:"duration"` // seconds
	AudioFiles []PexelsAudioFile `json:"audio_files"`
	User       struct {
		Name string `json:"name"`
	} `json:"user"`
}

type PexelsAudioResponse struct {
	Page         int           `json:"page"`
	PerPage      int           `json:"per_page"`
	TotalResults int           `json:"total_results"`
	Audio        []PexelsAudio `json:"audio"`
}

// SearchPexelsAudio searches for audio tracks from Pexels Audio API.
// Note: Requires separate audio approval from Pexels.
func SearchPexelsAudio(query string, perPage int) (*PexelsAudioResponse, error) {
	apiKey := os.Getenv("PEXELS_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("PEXELS_API_KEY is not set")
	}

	apiURL := fmt.Sprintf("https://api.pexels.com/v1/audio?query=%s&per_page=%d", url.QueryEscape(query), perPage)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 403 {
		return nil, fmt.Errorf("pexels_audio_not_available: API key tidak memiliki akses ke Pexels Audio")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pexels audio API error: %d", resp.StatusCode)
	}

	var result PexelsAudioResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ─── Pixabay Audio API (free fallback) ───

type PixabayAudioHit struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Duration int    `json:"duration"`
	URL      string `json:"url"`
	User     string `json:"user"`
}

type PixabayAudioResponse struct {
	Total     int               `json:"total"`
	TotalHits int               `json:"totalHits"`
	Hits      []PixabayAudioHit `json:"hits"`
}

// SearchPixabayAudio searches for music from Pixabay (free, no auth required for basic usage).
func SearchPixabayAudio(query string, perPage int) (*PixabayAudioResponse, error) {
	apiKey := os.Getenv("PIXABAY_API_KEY")
	if apiKey == "" {
		apiKey = "47268698-b2b0e38d64df1e72a7e12e28b"
	}

	apiURL := fmt.Sprintf("https://pixabay.com/api/audio/?key=%s&q=%s&per_page=%d&category=music",
		apiKey, url.QueryEscape(query), perPage)

	client := &http.Client{}
	resp, err := client.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pixabay audio API error: %d", resp.StatusCode)
	}

	var result PixabayAudioResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}
