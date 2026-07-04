package trends

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// ─── Data Structures ───

type TrendItem struct {
	Query        string   `json:"query"`
	Rank         int      `json:"rank"`
	TrafficValue string   `json:"traffic_value"` // e.g. "200K+"
	RelatedNews  []string `json:"related_news"`
	ExploreURL   string   `json:"explore_url"`
	Source       string   `json:"source"` // "google_trends"
}

type YouTubeTrendItem struct {
	Title       string `json:"title"`
	VideoID     string `json:"video_id"`
	Channel     string `json:"channel"`
	Views       string `json:"views"`
	PublishedAt string `json:"published_at"`
	Thumbnail   string `json:"thumbnail"`
	Link        string `json:"link"`
	Source      string `json:"source"` // "serpapi_youtube" or "yt_data_api"
}

type RelatedKeyword struct {
	Query string `json:"query"`
	Value string `json:"value"` // search volume or rising percentage
	Type  string `json:"type"`  // "top" or "rising"
}

type SyncedTrend struct {
	Keyword       string   `json:"keyword"`
	GoogleRank    int      `json:"google_rank"`
	GoogleTraffic string   `json:"google_traffic"`
	YouTubeHits   int      `json:"youtube_hits"`
	YouTubeTitles []string `json:"youtube_titles"`
	SyncScore     int      `json:"sync_score"` // higher = more platforms
}

type TrendDashboard struct {
	GoogleTrends  []TrendItem        `json:"google_trends"`
	YouTubeTrends []YouTubeTrendItem `json:"youtube_trends"`
	SyncedTrends  []SyncedTrend      `json:"synced_trends"`
	FetchedAt     time.Time          `json:"fetched_at"`
}

// ─── SerpAPI Helper ───

func serpAPIGet(params map[string]string) (map[string]interface{}, error) {
	apiKey := os.Getenv("SERPAPI_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("SERPAPI_KEY tidak diset di .env")
	}

	baseURL := "https://serpapi.com/search"
	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}
	q.Set("api_key", apiKey)
	q.Set("no_cache", "false")

	fullURL := baseURL + "?" + q.Encode()

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("SerpAPI request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("SerpAPI returned HTTP %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode SerpAPI response: %v", err)
	}

	return result, nil
}

// ─── Google Trends Trending Now ───

// FetchGoogleTrends fetches currently trending searches for a given geo (default "ID" for Indonesia).
func FetchGoogleTrends(geo string) ([]TrendItem, error) {
	if geo == "" {
		geo = "ID"
	}

	data, err := serpAPIGet(map[string]string{
		"engine":   "google_trends_trending_now",
		"geo":      geo,
		"hl":       "id",
	})
	if err != nil {
		return nil, err
	}

	// Parse trending searches from response
	trending, ok := data["trending_searches"]
	if !ok {
		return nil, fmt.Errorf("tidak ada trending_searches di response SerpAPI")
	}

	trendList, ok := trending.([]interface{})
	if !ok {
		return nil, fmt.Errorf("format trending_searches tidak valid")
	}

	var items []TrendItem
	for i, t := range trendList {
		tmap, ok := t.(map[string]interface{})
		if !ok {
			continue
		}

		query := safeStr(tmap, "query")
		if query == "" {
			// Try nested
			if q, ok := tmap["queries"].([]interface{}); ok && len(q) > 0 {
				if qm, ok := q[0].(map[string]interface{}); ok {
					query = safeStr(qm, "query")
				}
			}
		}

		traffic := safeStr(tmap, "formattedTraffic")
		if traffic == "" {
			traffic = safeStr(tmap, "traffic_volume")
		}

		item := TrendItem{
			Query:        query,
			Rank:         i + 1,
			TrafficValue: traffic,
			Source:       "google_trends",
		}

		// Extract explore URL
		if eu, ok := tmap["exploreLink"].(string); ok {
			item.ExploreURL = "https://trends.google.com" + eu
		}

		// Extract related news titles
		if articles, ok := tmap["articles"].([]interface{}); ok {
			for j, a := range articles {
				if j >= 3 {
					break
				}
				if am, ok := a.(map[string]interface{}); ok {
					if title, ok := am["title"].(string); ok {
						item.RelatedNews = append(item.RelatedNews, title)
					}
				}
			}
		}

		if item.Query != "" {
			items = append(items, item)
		}
	}

	return items, nil
}

// ─── YouTube Trending via SerpAPI ───

// FetchYouTubeTrendsSerpAPI uses SerpAPI's YouTube engine to find trending content in a specific country.
func FetchYouTubeTrendsSerpAPI(searchQuery string, countryCode string) ([]YouTubeTrendItem, error) {
	if countryCode == "" {
		countryCode = "ID"
	}
	countryCode = strings.ToUpper(countryCode)

	gl := strings.ToLower(countryCode)
	hl := "en"
	defaultQuery := "trending shorts"

	switch countryCode {
	case "ID":
		hl = "id"
		defaultQuery = "trending indonesia hari ini"
	case "MY":
		hl = "ms"
		defaultQuery = "trending malaysia hari ini"
	case "SG":
		hl = "en"
		defaultQuery = "trending singapore today"
	case "US":
		hl = "en"
		defaultQuery = "trending usa today"
	case "GB":
		gl = "uk"
		hl = "en"
		defaultQuery = "trending uk today"
	}

	if searchQuery == "" {
		searchQuery = defaultQuery
	}

	data, err := serpAPIGet(map[string]string{
		"engine":       "youtube",
		"search_query": searchQuery,
		"gl":           gl,
		"hl":           hl,
	})
	if err != nil {
		return nil, err
	}

	videoResults, ok := data["video_results"]
	if !ok {
		return nil, fmt.Errorf("tidak ada video_results di response SerpAPI")
	}

	videoList, ok := videoResults.([]interface{})
	if !ok {
		return nil, fmt.Errorf("format video_results tidak valid")
	}

	var items []YouTubeTrendItem
	for i, v := range videoList {
		if i >= 20 {
			break
		}
		vmap, ok := v.(map[string]interface{})
		if !ok {
			continue
		}

		item := YouTubeTrendItem{
			Title:   safeStr(vmap, "title"),
			VideoID: safeStr(vmap, "video_id"),
			Channel: safeStr(vmap, "channel"),
			Views:   safeStr(vmap, "views"),
			Link:    safeStr(vmap, "link"),
			Source:  "serpapi_youtube",
		}

		// Thumbnail
		if thumb, ok := vmap["thumbnail"].(map[string]interface{}); ok {
			item.Thumbnail = safeStr(thumb, "static")
		}
		if item.Thumbnail == "" {
			item.Thumbnail = fmt.Sprintf("https://i.ytimg.com/vi/%s/hqdefault.jpg", item.VideoID)
		}

		if item.Title != "" {
			items = append(items, item)
		}
	}

	return items, nil
}

// ─── YouTube Trending via YouTube Data API v3 ───

// FetchYouTubeTrendsDataAPI uses YouTube Data API v3 for the official "Most Popular" chart of a given region.
func FetchYouTubeTrendsDataAPI(countryCode string) ([]YouTubeTrendItem, error) {
	if countryCode == "" {
		countryCode = "ID"
	}
	countryCode = strings.ToUpper(countryCode)

	apiKey := os.Getenv("GOOGLE_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GOOGLE_API_KEY tidak diset")
	}

	apiURL := fmt.Sprintf(
		"https://www.googleapis.com/youtube/v3/videos?part=snippet,statistics&chart=mostPopular&regionCode=%s&maxResults=20&key=%s",
		countryCode,
		apiKey,
	)

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("YouTube Data API request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("YouTube Data API returned HTTP %d", resp.StatusCode)
	}

	var result struct {
		Items []struct {
			ID      string `json:"id"`
			Snippet struct {
				Title        string `json:"title"`
				ChannelTitle string `json:"channelTitle"`
				PublishedAt  string `json:"publishedAt"`
				Thumbnails   struct {
					High struct {
						URL string `json:"url"`
					} `json:"high"`
					Default struct {
						URL string `json:"url"`
					} `json:"default"`
				} `json:"thumbnails"`
			} `json:"snippet"`
			Statistics struct {
				ViewCount string `json:"viewCount"`
			} `json:"statistics"`
		} `json:"items"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode YouTube API response: %v", err)
	}

	var items []YouTubeTrendItem
	for _, v := range result.Items {
		thumbURL := v.Snippet.Thumbnails.High.URL
		if thumbURL == "" {
			thumbURL = v.Snippet.Thumbnails.Default.URL
		}

		items = append(items, YouTubeTrendItem{
			Title:       v.Snippet.Title,
			VideoID:     v.ID,
			Channel:     v.Snippet.ChannelTitle,
			Views:       formatViews(v.Statistics.ViewCount),
			PublishedAt: v.Snippet.PublishedAt,
			Thumbnail:   thumbURL,
			Link:        "https://www.youtube.com/watch?v=" + v.ID,
			Source:      "yt_data_api",
		})
	}

	return items, nil
}

// ─── Related Keywords ───

// FetchRelatedQueries fetches related queries for a keyword from Google Trends.
func FetchRelatedQueries(keyword string) ([]RelatedKeyword, error) {
	data, err := serpAPIGet(map[string]string{
		"engine":    "google_trends",
		"q":         keyword,
		"geo":       "ID",
		"data_type": "RELATED_QUERIES",
		"hl":        "id",
	})
	if err != nil {
		return nil, err
	}

	var keywords []RelatedKeyword

	// Extract related queries (top + rising)
	if rq, ok := data["related_queries"].(map[string]interface{}); ok {
		for _, qType := range []string{"top", "rising"} {
			if list, ok := rq[qType].([]interface{}); ok {
				for _, q := range list {
					if qmap, ok := q.(map[string]interface{}); ok {
						kw := RelatedKeyword{
							Query: safeStr(qmap, "query"),
							Value: safeStr(qmap, "value"),
							Type:  qType,
						}
						if kw.Query != "" {
							keywords = append(keywords, kw)
						}
					}
				}
			}
		}
	}

	return keywords, nil
}

// ─── Sync Algorithm ───

// SyncTrends computes the intersection between Google Trends and YouTube trends.
// Keywords from Google Trends that appear in YouTube video titles/channels are "synced".
func SyncTrends(googleTrends []TrendItem, ytTrends []YouTubeTrendItem) []SyncedTrend {
	var synced []SyncedTrend

	for _, gt := range googleTrends {
		queryLower := strings.ToLower(gt.Query)
		if queryLower == "" {
			continue
		}

		var matchTitles []string
		for _, yt := range ytTrends {
			titleLower := strings.ToLower(yt.Title)
			channelLower := strings.ToLower(yt.Channel)
			if strings.Contains(titleLower, queryLower) || strings.Contains(channelLower, queryLower) {
				matchTitles = append(matchTitles, yt.Title)
			}
		}

		if len(matchTitles) > 0 {
			synced = append(synced, SyncedTrend{
				Keyword:       gt.Query,
				GoogleRank:    gt.Rank,
				GoogleTraffic: gt.TrafficValue,
				YouTubeHits:   len(matchTitles),
				YouTubeTitles: matchTitles,
				SyncScore:     len(matchTitles)*2 + (20-gt.Rank), // weight by rank too
			})
		}
	}

	// Sort by SyncScore descending (simple bubble sort for small lists)
	for i := 0; i < len(synced); i++ {
		for j := i + 1; j < len(synced); j++ {
			if synced[j].SyncScore > synced[i].SyncScore {
				synced[i], synced[j] = synced[j], synced[i]
			}
		}
	}

	return synced
}

// ─── Helpers ───

func safeStr(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
		if f, ok := v.(float64); ok {
			return fmt.Sprintf("%.0f", f)
		}
	}
	return ""
}

func formatViews(s string) string {
	if s == "" {
		return "—"
	}
	// Parse number and format with K/M suffix
	var n int64
	fmt.Sscanf(s, "%d", &n)
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	case n >= 1_000:
		return fmt.Sprintf("%.1fK", float64(n)/1_000)
	default:
		return s
	}
}
