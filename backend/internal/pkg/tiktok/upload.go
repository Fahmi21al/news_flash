package tiktok

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// ─── Token storage ───

func getTokenPath() string {
	dir := filepath.Join(".", "data")
	os.MkdirAll(dir, 0700)
	return filepath.Join(dir, "tiktok_token.json")
}

type TikTokToken struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresIn    int64     `json:"expires_in"`
	OpenID       string    `json:"open_id"`
	Scope        string    `json:"scope"`
	TokenType    string    `json:"token_type"`
	ExpiresAt    time.Time `json:"expires_at"`
}

func (t *TikTokToken) Valid() bool {
	if t == nil || t.AccessToken == "" {
		return false
	}
	return time.Now().Before(t.ExpiresAt.Add(-30 * time.Second))
}

func loadToken() (*TikTokToken, error) {
	data, err := os.ReadFile(getTokenPath())
	if err != nil {
		return nil, err
	}
	var token TikTokToken
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, err
	}
	return &token, nil
}

func saveToken(token *TikTokToken) error {
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(getTokenPath(), data, 0600)
}

// ─── OAuth2 Config ───

func getClientID() string     { return os.Getenv("TIKTOK_CLIENT_ID") }
func getClientSecret() string { return os.Getenv("TIKTOK_CLIENT_SECRET") }

// IsConfigured checks if TikTok credentials are in env
func IsConfigured() bool {
	return getClientID() != "" && getClientSecret() != ""
}

// HasToken checks if a valid (or refreshable) token is stored
func HasToken() bool {
	token, err := loadToken()
	if err != nil {
		return false
	}
	if token.Valid() {
		return true
	}
	// Try refresh
	refreshed, err := refreshToken(token.RefreshToken)
	if err != nil {
		log.Printf("[TikTok] ❌ Token refresh failed: %v", err)
		return false
	}
	if err := saveToken(refreshed); err != nil {
		log.Printf("[TikTok] ⚠️  Failed to save refreshed token: %v", err)
	}
	return true
}

// GetAuthURL builds the TikTok OAuth2 authorization URL and starts the local callback server
func GetAuthURL() (string, error) {
	clientID := getClientID()
	if clientID == "" {
		return "", fmt.Errorf("TikTok Client ID not set. Add TIKTOK_CLIENT_ID to .env")
	}
	// TikTok OAuth2 v2 authorization endpoint
	url := fmt.Sprintf(
		"https://www.tiktok.com/v2/auth/authorize/?client_key=%s&scope=user.info.basic,video.publish,video.upload&response_type=code&redirect_uri=%s&state=tt-flash-news",
		clientID,
		"http://localhost:8086/tiktok/callback",
	)
	return url, nil
}

// HandleCallback starts a local HTTP server on :8086 to capture the OAuth2 code
func HandleCallback() (string, error) {
	codeChan := make(chan string, 1)
	errChan := make(chan error, 1)

	listener, err := net.Listen("tcp", ":8086")
	if err != nil {
		return "", fmt.Errorf("failed to listen on port 8086: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/tiktok/callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code == "" {
			errMsg := r.URL.Query().Get("error_description")
			if errMsg == "" {
				errMsg = "no code in callback"
			}
			errChan <- fmt.Errorf(errMsg)
			fmt.Fprintf(w, `<html><body style="background:#111;color:#f87171;font-family:sans-serif;display:flex;align-items:center;justify-content:center;min-height:100vh"><div style="text-align:center"><h1>❌ TikTok Auth Failed</h1><p>%s</p></div></body></html>`, errMsg)
			return
		}

		token, err := exchangeCode(code)
		if err != nil {
			errChan <- err
			fmt.Fprintf(w, `<html><body style="background:#111;color:#f87171;font-family:sans-serif;display:flex;align-items:center;justify-content:center;min-height:100vh"><div style="text-align:center"><h1>❌ Token Exchange Failed</h1><p>%v</p></div></body></html>`, err)
			return
		}

		if err := saveToken(token); err != nil {
			errChan <- fmt.Errorf("failed to save token: %v", err)
			return
		}

		log.Printf("[TikTok] ✅ OAuth2 complete — open_id: %s, scope: %s", token.OpenID, token.Scope)
		fmt.Fprintf(w, `<html><body style="background:#111;color:#4ade80;font-family:sans-serif;display:flex;align-items:center;justify-content:center;min-height:100vh">
			<div style="text-align:center">
				<h1>✅ TikTok Connected!</h1>
				<p>Kembali ke Flash News Studio untuk upload video.</p>
				<p style="color:#666;font-size:12px">Tab ini bisa ditutup.</p>
			</div>
		</body></html>`)
		codeChan <- "success"
	})

	server := &http.Server{Handler: mux}
	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	select {
	case <-codeChan:
		server.Close()
		return "success", nil
	case err := <-errChan:
		server.Close()
		return "", err
	case <-time.After(5 * time.Minute):
		server.Close()
		return "", fmt.Errorf("OAuth2 timeout: no callback received within 5 minutes")
	}
}

// exchangeCode trades an auth code for access + refresh tokens
func exchangeCode(code string) (*TikTokToken, error) {
	clientID := getClientID()
	clientSecret := getClientSecret()

	body := map[string]string{
		"client_key":    clientID,
		"client_secret": clientSecret,
		"code":          code,
		"grant_type":    "authorization_code",
		"redirect_uri":  "http://localhost:8086/tiktok/callback",
	}

	return postToken("https://open.tiktokapis.com/v2/oauth/token/", body)
}

// refreshToken uses the refresh_token to get a new access token
func refreshToken(refreshTok string) (*TikTokToken, error) {
	body := map[string]string{
		"client_key":    getClientID(),
		"client_secret": getClientSecret(),
		"grant_type":    "refresh_token",
		"refresh_token": refreshTok,
	}
	return postToken("https://open.tiktokapis.com/v2/oauth/token/", body)
}

func postToken(endpoint string, params map[string]string) (*TikTokToken, error) {
	jsonBytes, _ := json.Marshal(params)

	req, err := http.NewRequestWithContext(context.Background(), "POST", endpoint, bytes.NewReader(jsonBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	req.Header.Set("Cache-Control", "no-cache")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	var result struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int64  `json:"expires_in"`
		OpenID       string `json:"open_id"`
		Scope        string `json:"scope"`
		TokenType    string `json:"token_type"`
		// Error fields
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
		Message          string `json:"message"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("invalid response: %s", string(respBody))
	}

	if result.Error != "" || result.AccessToken == "" {
		msg := result.ErrorDescription
		if msg == "" {
			msg = result.Message
		}
		if msg == "" {
			msg = result.Error
		}
		return nil, fmt.Errorf("TikTok token error: %s", msg)
	}

	token := &TikTokToken{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresIn:    result.ExpiresIn,
		OpenID:       result.OpenID,
		Scope:        result.Scope,
		TokenType:    result.TokenType,
		ExpiresAt:    time.Now().Add(time.Duration(result.ExpiresIn) * time.Second),
	}
	return token, nil
}

// getValidToken returns the current token, refreshing if needed
func getValidToken() (*TikTokToken, error) {
	token, err := loadToken()
	if err != nil {
		return nil, fmt.Errorf("not authenticated. Please connect TikTok first")
	}
	if token.Valid() {
		return token, nil
	}
	if token.RefreshToken == "" {
		os.Remove(getTokenPath())
		return nil, fmt.Errorf("token expired and no refresh token. Please reconnect TikTok")
	}
	log.Printf("[TikTok] 🔄 Access token expired, refreshing...")
	newToken, err := refreshToken(token.RefreshToken)
	if err != nil {
		os.Remove(getTokenPath())
		return nil, fmt.Errorf("token refresh failed. Please reconnect TikTok: %v", err)
	}
	if err := saveToken(newToken); err != nil {
		log.Printf("[TikTok] ⚠️  Failed to save refreshed token: %v", err)
	}
	return newToken, nil
}

// ─── User Info ───

type UserInfo struct {
	DisplayName string `json:"display_name"`
	AvatarURL   string `json:"avatar_url"`
	OpenID      string `json:"open_id"`
	UnionID     string `json:"union_id"`
}

// GetUserInfo fetches the authenticated TikTok user's basic info
func GetUserInfo() (*UserInfo, error) {
	token, err := getValidToken()
	if err != nil {
		return nil, err
	}

	req, _ := http.NewRequestWithContext(context.Background(), "GET",
		"https://open.tiktokapis.com/v2/user/info/?fields=open_id,union_id,avatar_url,display_name",
		nil)
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("user info request failed: %v", err)
	}
	defer resp.Body.Close()

	var result struct {
		Data struct {
			User struct {
				OpenID      string `json:"open_id"`
				UnionID     string `json:"union_id"`
				AvatarURL   string `json:"avatar_url"`
				DisplayName string `json:"display_name"`
			} `json:"user"`
		} `json:"data"`
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("invalid user info response: %v", err)
	}

	if result.Error.Code != "" && result.Error.Code != "ok" {
		return nil, fmt.Errorf("TikTok API error: %s", result.Error.Message)
	}

	return &UserInfo{
		OpenID:      result.Data.User.OpenID,
		UnionID:     result.Data.User.UnionID,
		AvatarURL:   result.Data.User.AvatarURL,
		DisplayName: result.Data.User.DisplayName,
	}, nil
}

// ─── Upload ───

type UploadRequest struct {
	VideoPath    string `json:"video_path"`
	Title        string `json:"title"`
	PrivacyLevel string `json:"privacy_level"` // PUBLIC_TO_EVERYONE, MUTUAL_FOLLOW_FRIENDS, FOLLOWER_OF_CREATOR, SELF_ONLY
}

type UploadResult struct {
	PublishID string `json:"publish_id"`
	Status    string `json:"status"`
}

// UploadVideo uploads a video to TikTok using the Content Posting API v2 (FILE_UPLOAD)
func UploadVideo(req UploadRequest) (*UploadResult, error) {
	token, err := getValidToken()
	if err != nil {
		return nil, err
	}

	// Get video file size
	fi, err := os.Stat(req.VideoPath)
	if err != nil {
		return nil, fmt.Errorf("cannot stat video file: %v", err)
	}
	videoSize := fi.Size()

	// Chunk size: use file size directly if <= 64MB (single chunk)
	const maxChunkSize = 64 * 1024 * 1024 // 64 MB
	chunkSize := videoSize
	if chunkSize > maxChunkSize {
		chunkSize = maxChunkSize
	}
	totalChunks := int64(1)
	if videoSize > maxChunkSize {
		totalChunks = (videoSize + maxChunkSize - 1) / maxChunkSize
	}

	privacyLevel := req.PrivacyLevel
	if privacyLevel == "" {
		privacyLevel = "SELF_ONLY" // safe default for sandbox
	}

	// Step 1: Initialize upload
	initPayload := map[string]interface{}{
		"post_info": map[string]interface{}{
			"title":                    req.Title,
			"privacy_level":            privacyLevel,
			"disable_comment":          false,
			"disable_duet":             false,
			"disable_stitch":           false,
			"video_cover_timestamp_ms": 1000,
		},
		"source_info": map[string]interface{}{
			"source":            "FILE_UPLOAD",
			"video_size":        videoSize,
			"chunk_size":        chunkSize,
			"total_chunk_count": totalChunks,
		},
	}

	initBody, _ := json.Marshal(initPayload)
	initReq, _ := http.NewRequestWithContext(context.Background(), "POST",
		"https://open.tiktokapis.com/v2/post/publish/video/init/",
		bytes.NewReader(initBody))
	initReq.Header.Set("Authorization", "Bearer "+token.AccessToken)
	initReq.Header.Set("Content-Type", "application/json; charset=UTF-8")

	initResp, err := http.DefaultClient.Do(initReq)
	if err != nil {
		return nil, fmt.Errorf("upload init request failed: %v", err)
	}
	defer initResp.Body.Close()

	var initResult struct {
		Data struct {
			PublishID string `json:"publish_id"`
			UploadURL string `json:"upload_url"`
		} `json:"data"`
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}

	initRespBody, _ := io.ReadAll(initResp.Body)
	if err := json.Unmarshal(initRespBody, &initResult); err != nil {
		return nil, fmt.Errorf("invalid init response: %s", string(initRespBody))
	}

	if initResult.Error.Code != "" && initResult.Error.Code != "ok" {
		return nil, fmt.Errorf("TikTok init error (%s): %s", initResult.Error.Code, initResult.Error.Message)
	}

	publishID := initResult.Data.PublishID
	uploadURL := initResult.Data.UploadURL

	if publishID == "" || uploadURL == "" {
		return nil, fmt.Errorf("TikTok init returned empty publish_id or upload_url: %s", string(initRespBody))
	}

	log.Printf("[TikTok] 📤 Upload initialized — publish_id: %s", publishID)

	// Step 2: Upload the file (PUT request, chunked or single)
	file, err := os.Open(req.VideoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open video: %v", err)
	}
	defer file.Close()

	var chunkIndex int64
	for chunkIndex = 0; chunkIndex < totalChunks; chunkIndex++ {
		startByte := chunkIndex * chunkSize
		endByte := startByte + chunkSize - 1
		if endByte >= videoSize {
			endByte = videoSize - 1
		}
		thisChunkSize := endByte - startByte + 1

		chunkData := make([]byte, thisChunkSize)
		_, err := io.ReadFull(file, chunkData)
		if err != nil {
			return nil, fmt.Errorf("failed to read chunk %d: %v", chunkIndex, err)
		}

		putReq, _ := http.NewRequestWithContext(context.Background(), "PUT",
			uploadURL,
			bytes.NewReader(chunkData))
		putReq.Header.Set("Content-Type", "video/mp4")
		putReq.Header.Set("Content-Range",
			fmt.Sprintf("bytes %d-%d/%d", startByte, endByte, videoSize))
		putReq.ContentLength = thisChunkSize

		putResp, err := http.DefaultClient.Do(putReq)
		if err != nil {
			return nil, fmt.Errorf("chunk %d upload failed: %v", chunkIndex, err)
		}
		putResp.Body.Close()

		if putResp.StatusCode >= 300 {
			return nil, fmt.Errorf("chunk %d upload HTTP error: %d", chunkIndex, putResp.StatusCode)
		}

		log.Printf("[TikTok] 📦 Chunk %d/%d uploaded (%d bytes)", chunkIndex+1, totalChunks, thisChunkSize)
	}

	log.Printf("[TikTok] ✅ File upload complete — publish_id: %s", publishID)

	return &UploadResult{
		PublishID: publishID,
		Status:    "processing",
	}, nil
}

// GetPublishStatus polls the TikTok API for upload/publish status
func GetPublishStatus(publishID string) (string, error) {
	token, err := getValidToken()
	if err != nil {
		return "", err
	}

	body, _ := json.Marshal(map[string]string{"publish_id": publishID})
	req, _ := http.NewRequestWithContext(context.Background(), "POST",
		"https://open.tiktokapis.com/v2/post/publish/status/fetch/",
		bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("status request failed: %v", err)
	}
	defer resp.Body.Close()

	var result struct {
		Data struct {
			Status       string `json:"status"`
			PublicaitonID string `json:"publicaiton_id"`
			FailReason   string `json:"fail_reason"`
		} `json:"data"`
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("invalid status response: %v", err)
	}

	if result.Error.Code != "" && result.Error.Code != "ok" {
		return "", fmt.Errorf("TikTok status error: %s", result.Error.Message)
	}

	if result.Data.FailReason != "" {
		return "failed: " + result.Data.FailReason, nil
	}

	return result.Data.Status, nil
}

// DisconnectAccount removes the stored TikTok token
func DisconnectAccount() error {
	path := getTokenPath()
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}
	return os.Remove(path)
}
