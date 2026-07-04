package youtube

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	yt "google.golang.org/api/youtube/v3"
	"google.golang.org/api/option"
)

var oauthConfig *oauth2.Config

func getTokenPath() string {
	dir := filepath.Join(".", "data")
	os.MkdirAll(dir, 0700)
	return filepath.Join(dir, "youtube_token.json")
}

type ChannelRegistryEntry struct {
	ChannelID   string `json:"channel_id"`
	Name        string `json:"name"`
	Thumbnail   string `json:"thumbnail"`
	Subscribers uint64 `json:"subscribers"`
	TokenFile   string `json:"token_file"`
}

var registryMu sync.Mutex

func getRegistryPath() string {
	return filepath.Join(".", "data", "youtube_channels.json")
}

func loadRegistry() ([]ChannelRegistryEntry, error) {
	registryMu.Lock()
	defer registryMu.Unlock()

	path := getRegistryPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []ChannelRegistryEntry{}, nil
		}
		return nil, err
	}
	var registry []ChannelRegistryEntry
	err = json.Unmarshal(data, &registry)
	return registry, err
}

func saveRegistry(registry []ChannelRegistryEntry) error {
	registryMu.Lock()
	defer registryMu.Unlock()

	data, err := json.MarshalIndent(registry, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(getRegistryPath(), data, 0600)
}

func getChannelTokenPath(channelID string) string {
	dir := filepath.Join(".", "data")
	os.MkdirAll(dir, 0700)
	if channelID == "" {
		return filepath.Join(dir, "youtube_token.json")
	}
	return filepath.Join(dir, fmt.Sprintf("youtube_token_%s.json", channelID))
}

func loadChannelToken(channelID string) (*oauth2.Token, error) {
	data, err := os.ReadFile(getChannelTokenPath(channelID))
	if err != nil {
		if channelID != "" {
			data, err = os.ReadFile(getChannelTokenPath(""))
		}
		if err != nil {
			return nil, err
		}
	}
	var token oauth2.Token
	err = json.Unmarshal(data, &token)
	return &token, err
}

func saveChannelToken(channelID string, token *oauth2.Token) error {
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return err
	}
	err = os.WriteFile(getChannelTokenPath(channelID), data, 0600)
	if err != nil {
		return err
	}
	// Also sync to main token
	return os.WriteFile(getChannelTokenPath(""), data, 0600)
}

func getValidClientForChannel(cfg *oauth2.Config, channelID string) (*http.Client, error) {
	token, err := loadChannelToken(channelID)
	if err != nil {
		return nil, fmt.Errorf("not authenticated. Please connect YouTube first")
	}

	ctx := context.Background()
	tokenSource := cfg.TokenSource(ctx, token)

	newToken, err := tokenSource.Token()
	if err != nil {
		log.Printf("[YouTube] ❌ Token refresh failed for channel %s: %v", channelID, err)
		os.Remove(getChannelTokenPath(channelID))
		return nil, fmt.Errorf("token expired or revoked, please reconnect YouTube: %v", err)
	}

	if newToken.AccessToken != token.AccessToken || newToken.RefreshToken != token.RefreshToken {
		log.Printf("[YouTube] 🔄 Token refreshed for channel %s — saving updated token", channelID)
		if err := saveChannelToken(channelID, newToken); err != nil {
			log.Printf("[YouTube] ⚠️  Failed to save refreshed token: %v", err)
		}
	}

	return oauth2.NewClient(ctx, oauth2.StaticTokenSource(newToken)), nil
}

func getOAuthConfig() *oauth2.Config {
	if oauthConfig != nil {
		return oauthConfig
	}

	clientID := os.Getenv("YOUTUBE_CLIENT_ID")
	clientSecret := os.Getenv("YOUTUBE_CLIENT_SECRET")

	if clientID == "" || clientSecret == "" {
		return nil
	}

	oauthConfig = &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Scopes:       []string{yt.YoutubeUploadScope, yt.YoutubeReadonlyScope},
		Endpoint:     google.Endpoint,
		RedirectURL:  "http://localhost:8085/callback",
	}

	return oauthConfig
}

// IsConfigured checks if YouTube OAuth credentials are set
func IsConfigured() bool {
	return os.Getenv("YOUTUBE_CLIENT_ID") != "" && os.Getenv("YOUTUBE_CLIENT_SECRET") != ""
}

// HasToken checks if a saved OAuth token exists.
func HasToken() bool {
	reg, err := loadRegistry()
	if err == nil && len(reg) > 0 {
		return true
	}
	_, err = os.Stat(getChannelTokenPath(""))
	return err == nil
}

func loadToken() (*oauth2.Token, error) {
	return loadChannelToken("")
}

func saveToken(token *oauth2.Token) error {
	return saveChannelToken("", token)
}

// getValidClient loads the default token and returns an HTTP client.
func getValidClient(cfg *oauth2.Config) (*http.Client, error) {
	return getValidClientForChannel(cfg, "")
}

// GetAuthURL returns the OAuth2 consent URL.
func GetAuthURL() (string, error) {
	cfg := getOAuthConfig()
	if cfg == nil {
		return "", fmt.Errorf("YouTube OAuth not configured. Set YOUTUBE_CLIENT_ID and YOUTUBE_CLIENT_SECRET in .env")
	}
	url := cfg.AuthCodeURL("state-token", oauth2.AccessTypeOffline, oauth2.ApprovalForce)
	return url, nil
}

// HandleCallback starts a temporary HTTP server to receive the OAuth2 callback
func HandleCallback() (string, error) {
	cfg := getOAuthConfig()
	if cfg == nil {
		return "", fmt.Errorf("YouTube OAuth not configured")
	}

	codeChan := make(chan string, 1)
	errChan := make(chan error, 1)

	listener, err := net.Listen("tcp", ":8085")
	if err != nil {
		return "", fmt.Errorf("failed to listen on port 8085: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code == "" {
			errChan <- fmt.Errorf("no code in callback")
			fmt.Fprintf(w, "<html><body><h1>❌ Error</h1><p>No auth code received</p></body></html>")
			return
		}

		token, err := cfg.Exchange(context.Background(), code)
		if err != nil {
			errChan <- fmt.Errorf("token exchange failed: %v", err)
			fmt.Fprintf(w, "<html><body><h1>❌ Error</h1><p>%v</p></body></html>", err)
			return
		}

		// Log token details for debugging
		log.Printf("[YouTube] 🔑 Token received — has refresh_token: %v, expires: %s",
			token.RefreshToken != "", token.Expiry.Format(time.RFC3339))

		// Fetch channel info to save token uniquely under channel ID
		tempClient := oauth2.NewClient(context.Background(), oauth2.StaticTokenSource(token))
		service, err := yt.NewService(context.Background(), option.WithHTTPClient(tempClient))
		if err != nil {
			errChan <- fmt.Errorf("failed to create YouTube service: %v", err)
			fmt.Fprintf(w, "<html><body><h1>❌ Error</h1><p>%v</p></body></html>", err)
			return
		}

		resp, err := service.Channels.List([]string{"snippet", "statistics"}).Mine(true).Do()
		if err != nil || len(resp.Items) == 0 {
			errChan <- fmt.Errorf("failed to get channel details: %v", err)
			fmt.Fprintf(w, "<html><body><h1>❌ Error</h1><p>Failed to retrieve channel ID</p></body></html>")
			return
		}

		ch := resp.Items[0]
		channelID := ch.Id
		channelName := ch.Snippet.Title
		thumbnail := ""
		if ch.Snippet.Thumbnails != nil && ch.Snippet.Thumbnails.Default != nil {
			thumbnail = ch.Snippet.Thumbnails.Default.Url
		}
		var subscribers uint64
		if ch.Statistics != nil {
			subscribers = ch.Statistics.SubscriberCount
		}

		// Save specific channel token
		if err := saveChannelToken(channelID, token); err != nil {
			errChan <- fmt.Errorf("failed to save channel token: %v", err)
			fmt.Fprintf(w, "<html><body><h1>❌ Error</h1><p>%v</p></body></html>", err)
			return
		}

		// Update registry
		reg, _ := loadRegistry()
		found := false
		for i, entry := range reg {
			if entry.ChannelID == channelID {
				reg[i].Name = channelName
				reg[i].Thumbnail = thumbnail
				reg[i].Subscribers = subscribers
				found = true
				break
			}
		}
		if !found {
			reg = append(reg, ChannelRegistryEntry{
				ChannelID:   channelID,
				Name:        channelName,
				Thumbnail:   thumbnail,
				Subscribers: subscribers,
				TokenFile:   fmt.Sprintf("youtube_token_%s.json", channelID),
			})
		}
		if err := saveRegistry(reg); err != nil {
			log.Printf("[YouTube] ⚠️ Failed to save channel registry: %v", err)
		}

		fmt.Fprintf(w, `<html><body style="background:#111;color:#4ade80;font-family:sans-serif;display:flex;align-items:center;justify-content:center;min-height:100vh">
			<div style="text-align:center">
				<h1>✅ YouTube Connected!</h1>
				<p>Channel: <b>%s</b></p>
				<p>Kembali ke Flash News Studio untuk upload video.</p>
				<p style="color:#666;font-size:12px">Tab ini bisa ditutup.</p>
			</div>
		</body></html>`, channelName)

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
	}
}

// ExchangeCode exchanges an auth code for a token
func ExchangeCode(code string) error {
	cfg := getOAuthConfig()
	if cfg == nil {
		return fmt.Errorf("YouTube OAuth not configured")
	}

	token, err := cfg.Exchange(context.Background(), code)
	if err != nil {
		return fmt.Errorf("token exchange failed: %v", err)
	}

	return saveToken(token)
}

type UploadRequest struct {
	VideoPath   string `json:"video_path"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Tags        string `json:"tags"`
	ChannelID   string `json:"channel_id"`
}

type UploadResult struct {
	VideoID string `json:"video_id"`
	URL     string `json:"url"`
}

// UploadVideo uploads a video to YouTube as a Short
func UploadVideo(req UploadRequest) (*UploadResult, error) {
	cfg := getOAuthConfig()
	if cfg == nil {
		return nil, fmt.Errorf("YouTube OAuth not configured")
	}

	// Get client for selected channel
	client, err := getValidClientForChannel(cfg, req.ChannelID)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	service, err := yt.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("failed to create YouTube service: %v", err)
	}

	// Open video file
	file, err := os.Open(req.VideoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open video: %v", err)
	}
	defer file.Close()

	// Parse tags
	var tags []string
	for _, t := range strings.Split(req.Tags, " ") {
		t = strings.TrimSpace(t)
		t = strings.TrimPrefix(t, "#")
		if t != "" {
			tags = append(tags, t)
		}
	}

	// Ensure #Shorts tag is present
	hasShorts := false
	for _, t := range tags {
		if strings.EqualFold(t, "shorts") {
			hasShorts = true
			break
		}
	}
	if !hasShorts {
		tags = append(tags, "Shorts")
	}

	upload := &yt.Video{
		Snippet: &yt.VideoSnippet{
			Title:       req.Title,
			Description: req.Description + "\n\n#Shorts",
			Tags:        tags,
			CategoryId:  "25", // News & Politics
		},
		Status: &yt.VideoStatus{
			PrivacyStatus:           "public",
			SelfDeclaredMadeForKids: false,
		},
	}

	log.Printf("[YouTube] Uploading: %s", req.Title)

	call := service.Videos.Insert([]string{"snippet", "status"}, upload)
	call.Media(file)

	response, err := call.Do()
	if err != nil {
		// Check if token expired (shouldn't happen now with proactive refresh, but just in case)
		if strings.Contains(err.Error(), "401") || strings.Contains(err.Error(), "invalid_grant") {
			os.Remove(getTokenPath())
			return nil, fmt.Errorf("token expired, please reconnect YouTube")
		}
		return nil, fmt.Errorf("upload failed: %v", err)
	}

	result := &UploadResult{
		VideoID: response.Id,
		URL:     fmt.Sprintf("https://youtube.com/shorts/%s", response.Id),
	}

	log.Printf("[YouTube] ✅ Uploaded: %s", result.URL)

	return result, nil
}

// ChannelInfo holds basic YouTube channel details
type ChannelInfo struct {
	Name        string `json:"name"`
	Thumbnail   string `json:"thumbnail"`
	Subscribers uint64 `json:"subscribers"`
	ChannelID   string `json:"channel_id"`
}

// GetChannelInfo retrieves the authenticated user's YouTube channel info
func GetChannelInfo() (*ChannelInfo, error) {
	cfg := getOAuthConfig()
	if cfg == nil {
		return nil, fmt.Errorf("YouTube OAuth not configured")
	}

	// Get a valid (refreshed) client
	client, err := getValidClient(cfg)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	service, err := yt.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("failed to create YouTube service: %v", err)
	}

	call := service.Channels.List([]string{"snippet", "statistics"}).Mine(true)
	resp, err := call.Do()
	if err != nil {
		// Token might be expired (shouldn't happen with proactive refresh)
		if strings.Contains(err.Error(), "401") || strings.Contains(err.Error(), "invalid_grant") {
			os.Remove(getTokenPath())
			return nil, fmt.Errorf("token expired, please reconnect")
		}
		return nil, fmt.Errorf("failed to get channel info: %v", err)
	}

	if len(resp.Items) == 0 {
		return nil, fmt.Errorf("no channel found")
	}

	ch := resp.Items[0]
	thumb := ""
	if ch.Snippet.Thumbnails != nil && ch.Snippet.Thumbnails.Default != nil {
		thumb = ch.Snippet.Thumbnails.Default.Url
	}

	return &ChannelInfo{
		Name:        ch.Snippet.Title,
		Thumbnail:   thumb,
		Subscribers: ch.Statistics.SubscriberCount,
		ChannelID:   ch.Id,
	}, nil
}

// ─── Cached YouTube Upload Count ───

var (
	cachedUploadCount    int
	cachedUploadCountErr error
	cachedUploadCountAt  time.Time
	uploadCountCacheTTL  = 5 * time.Minute
	uploadCountMu        sync.Mutex
)

// GetUploadCountLast24h returns the number of videos uploaded by the authenticated
// user in the last 24 hours, queried directly from the YouTube Data API.
// Results are cached for 5 minutes to preserve API quota (search.list = 100 units/call).
func GetUploadCountLast24h() (int, error) {
	uploadCountMu.Lock()
	defer uploadCountMu.Unlock()

	// Return cached value if still fresh
	if !cachedUploadCountAt.IsZero() && time.Since(cachedUploadCountAt) < uploadCountCacheTTL {
		log.Printf("[YouTube] 📊 Upload count (cached): %d", cachedUploadCount)
		return cachedUploadCount, cachedUploadCountErr
	}

	// Fetch fresh data
	count, err := fetchUploadCountFromAPI()
	cachedUploadCount = count
	cachedUploadCountErr = err
	cachedUploadCountAt = time.Now()

	return count, err
}

// InvalidateUploadCountCache clears the cache so the next call fetches fresh data
func InvalidateUploadCountCache() {
	uploadCountMu.Lock()
	defer uploadCountMu.Unlock()
	cachedUploadCountAt = time.Time{} // zero time = expired
	log.Printf("[YouTube] 🔄 Upload count cache invalidated")
}

func fetchUploadCountFromAPI() (int, error) {
	cfg := getOAuthConfig()
	if cfg == nil {
		return 0, fmt.Errorf("YouTube OAuth not configured")
	}

	// Get a valid (refreshed) client
	client, err := getValidClient(cfg)
	if err != nil {
		return 0, err
	}

	ctx := context.Background()
	service, err := yt.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return 0, fmt.Errorf("failed to create YouTube service: %v", err)
	}

	// Step 1: Get the uploads playlist ID from the channel (1 quota unit)
	channelResp, err := service.Channels.List([]string{"contentDetails"}).Mine(true).Do()
	if err != nil {
		if strings.Contains(err.Error(), "401") || strings.Contains(err.Error(), "invalid_grant") {
			os.Remove(getTokenPath())
			return 0, fmt.Errorf("token expired, please reconnect")
		}
		return 0, fmt.Errorf("YouTube API error (channels): %v", err)
	}

	if len(channelResp.Items) == 0 {
		return 0, fmt.Errorf("no channel found")
	}

	uploadsPlaylistID := channelResp.Items[0].ContentDetails.RelatedPlaylists.Uploads
	if uploadsPlaylistID == "" {
		return 0, fmt.Errorf("uploads playlist not found")
	}

	// Step 2: List recent videos from the uploads playlist (1 quota unit per page)
	cutoff := time.Now().Add(-24 * time.Hour)
	count := 0
	nextPageToken := ""

	for {
		call := service.PlaylistItems.List([]string{"snippet"}).
			PlaylistId(uploadsPlaylistID).
			MaxResults(50)

		if nextPageToken != "" {
			call = call.PageToken(nextPageToken)
		}

		resp, err := call.Do()
		if err != nil {
			return 0, fmt.Errorf("YouTube API error (playlist): %v", err)
		}

		allOlderThanCutoff := true
		for _, item := range resp.Items {
			publishedAt := item.Snippet.PublishedAt
			if publishedAt == "" {
				continue
			}
			pubTime, parseErr := time.Parse(time.RFC3339, publishedAt)
			if parseErr != nil {
				continue
			}

			if pubTime.After(cutoff) {
				count++
				allOlderThanCutoff = false
			} else {
				// Videos are in reverse chronological order,
				// once we hit one older than 24h, all subsequent will be older too
				allOlderThanCutoff = true
			}
		}

		// Stop if we've passed the 24h window or no more pages
		if allOlderThanCutoff || resp.NextPageToken == "" {
			break
		}
		nextPageToken = resp.NextPageToken
	}

	log.Printf("[YouTube] 📊 Upload count last 24h from API: %d", count)
	return count, nil
}

// ListConnectedChannels returns the list of all authenticated YouTube channels
func ListConnectedChannels() ([]ChannelRegistryEntry, error) {
	return loadRegistry()
}

// DisconnectChannel removes the stored token for a specific YouTube channel
func DisconnectChannel(channelID string) error {
	path := getChannelTokenPath(channelID)
	if _, err := os.Stat(path); err == nil {
		os.Remove(path)
	}

	reg, _ := loadRegistry()
	var newReg []ChannelRegistryEntry
	for _, entry := range reg {
		if entry.ChannelID != channelID {
			newReg = append(newReg, entry)
		}
	}
	saveRegistry(newReg)

	// If no channels remain, remove default token
	if len(newReg) == 0 {
		os.Remove(getChannelTokenPath(""))
	} else {
		// Update default token to the first channel in registry
		token, err := loadChannelToken(newReg[0].ChannelID)
		if err == nil {
			data, _ := json.MarshalIndent(token, "", "  ")
			os.WriteFile(getChannelTokenPath(""), data, 0600)
		}
	}

	return nil
}

// DisconnectAccount removes the default OAuth token and first connected channel
func DisconnectAccount() error {
	reg, _ := loadRegistry()
	if len(reg) > 0 {
		return DisconnectChannel(reg[0].ChannelID)
	}
	path := getChannelTokenPath("")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}
	return os.Remove(path)
}
