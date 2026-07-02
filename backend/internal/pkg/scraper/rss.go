package scraper

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mmcdole/gofeed"
)

type NewsItem struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Content     string    `json:"content"`
	URL         string    `json:"url"`
	ImageURL    string    `json:"image_url"`
	SourceName  string    `json:"source_name"`
	Category    string    `json:"category"`
	PublishedAt time.Time `json:"published_at"`
}

// MaxNewsItems is the number of news items to return per source
const MaxNewsItems = 25

// =========================================================================
// Direct RSS Feed Map — per Source per Category
// =========================================================================

// directRSSFeeds maps source → category → feed URL
// All feeds return direct article URLs with embedded images (enclosure / media:content)
var directRSSFeeds = map[string]map[string]string{
	"Detik.com": {
		"Nasional":      "https://news.detik.com/rss",
		"Ekonomi":       "https://finance.detik.com/rss",
		"Politik":       "https://news.detik.com/rss",
		"Teknologi":     "https://inet.detik.com/rss",
		"Entertainment": "https://hot.detik.com/rss",
		"Olahraga":      "https://sport.detik.com/rss",
		"Internasional": "https://news.detik.com/rss",
	},
	"Kompas.com": {
		// Kompas API RSS — returns articles with images
		"Nasional":      "https://rss.kompas.com/api/feed/social?apikey=bc58c81819dff4b8d5c53540a2fc7ffd83e6314a",
		"Ekonomi":       "https://rss.kompas.com/api/feed/social?apikey=bc58c81819dff4b8d5c53540a2fc7ffd83e6314a",
		"Politik":       "https://rss.kompas.com/api/feed/social?apikey=bc58c81819dff4b8d5c53540a2fc7ffd83e6314a",
		"Teknologi":     "https://rss.kompas.com/api/feed/social?apikey=bc58c81819dff4b8d5c53540a2fc7ffd83e6314a",
		"Entertainment": "https://rss.kompas.com/api/feed/social?apikey=bc58c81819dff4b8d5c53540a2fc7ffd83e6314a",
		"Olahraga":      "https://rss.kompas.com/api/feed/social?apikey=bc58c81819dff4b8d5c53540a2fc7ffd83e6314a",
		"Internasional": "https://rss.kompas.com/api/feed/social?apikey=bc58c81819dff4b8d5c53540a2fc7ffd83e6314a",
	},
	"CNN Indonesia": {
		"Nasional":      "https://www.cnnindonesia.com/nasional/rss",
		"Ekonomi":       "https://www.cnnindonesia.com/ekonomi/rss",
		"Politik":       "https://www.cnnindonesia.com/nasional/rss",
		"Teknologi":     "https://www.cnnindonesia.com/teknologi/rss",
		"Entertainment": "https://www.cnnindonesia.com/hiburan/rss",
		"Olahraga":      "https://www.cnnindonesia.com/olahraga/rss",
		"Internasional": "https://www.cnnindonesia.com/internasional/rss",
	},
	"Republika": {
		"Nasional":      "https://www.republika.co.id/rss/nasional/",
		"Ekonomi":       "https://www.republika.co.id/rss/ekonomi/",
		"Politik":       "https://www.republika.co.id/rss/nasional/",
		"Teknologi":     "https://www.republika.co.id/rss/nasional/",
		"Entertainment": "https://www.republika.co.id/rss/nasional/",
		"Olahraga":      "https://www.republika.co.id/rss/nasional/",
		"Internasional": "https://www.republika.co.id/rss/internasional/",
	},
	"Antara": {
		"Nasional":      "https://www.antaranews.com/rss/top-news.xml",
		"Ekonomi":       "https://www.antaranews.com/rss/ekonomi.xml",
		"Politik":       "https://www.antaranews.com/rss/politik.xml",
		"Teknologi":     "https://www.antaranews.com/rss/tekno.xml",
		"Entertainment": "https://www.antaranews.com/rss/hiburan.xml",
		"Olahraga":      "https://www.antaranews.com/rss/olahraga.xml",
		"Internasional": "https://www.antaranews.com/rss/dunia.xml",
	},
}

// ScrapeTrendingNews tries: Direct RSS → NewsAPI → NewsDataHub
func ScrapeTrendingNews(source string, category string) ([]NewsItem, error) {
	// 1. Try Direct RSS Feed
	log.Printf("[Scraper] Trying direct RSS feed for source: %s, category: %s", source, category)
	items, err := scrapeFromDirectRSS(source, category)
	if err == nil && len(items) > 0 {
		log.Printf("[Scraper] ✅ Direct RSS returned %d items", len(items))
		return items, nil
	}
	if err != nil {
		log.Printf("[Scraper] Direct RSS failed: %v", err)
	} else {
		log.Printf("[Scraper] Direct RSS returned 0 items")
	}

	// 2. Fallback to NewsAPI
	log.Printf("[Scraper] Falling back to NewsAPI...")
	items, err = scrapeFromNewsAPI(category)
	if err == nil && len(items) > 0 {
		log.Printf("[Scraper] ✅ NewsAPI returned %d items", len(items))
		return items, nil
	}
	if err != nil {
		log.Printf("[Scraper] NewsAPI failed: %v", err)
	}

	// 3. Final fallback to NewsDataHub
	log.Printf("[Scraper] Falling back to NewsDataHub...")
	items, err = scrapeFromNewsDataHub(category)
	if err == nil && len(items) > 0 {
		log.Printf("[Scraper] ✅ NewsDataHub returned %d items", len(items))
		return items, nil
	}
	if err != nil {
		log.Printf("[Scraper] NewsDataHub failed: %v", err)
	}

	return nil, fmt.Errorf("all news sources failed (RSS + NewsAPI + NewsDataHub)")
}

// =========================================================================
// Source 1: Direct RSS Feed
// =========================================================================

// newRSSHTTPClient creates an HTTP client with browser-like headers for RSS fetching
func newRSSHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 20 * time.Second,
		Transport: &rssTransport{
			base: http.DefaultTransport,
		},
	}
}

type rssTransport struct {
	base http.RoundTripper
}

func (t *rssTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/rss+xml, application/xml, text/xml, application/xhtml+xml, text/html, */*")
	req.Header.Set("Accept-Language", "id-ID,id;q=0.9,en-US;q=0.8,en;q=0.7")
	req.Header.Set("Accept-Encoding", "identity")
	return t.base.RoundTrip(req)
}

// scrapeFromDirectRSS fetches news from the source's own RSS feed
func scrapeFromDirectRSS(source string, category string) ([]NewsItem, error) {
	categoryFeeds, exists := directRSSFeeds[source]
	if !exists {
		return nil, fmt.Errorf("unknown source: %s", source)
	}

	feedURL, exists := categoryFeeds[category]
	if !exists {
		// Fallback to "Nasional" category
		feedURL = categoryFeeds["Nasional"]
		if feedURL == "" {
			return nil, fmt.Errorf("no RSS feed for source %s category %s", source, category)
		}
	}

	log.Printf("[Scraper] Direct RSS URL: %s", feedURL)

	fp := gofeed.NewParser()
	fp.Client = newRSSHTTPClient()
	feed, err := fp.ParseURL(feedURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse RSS for %s/%s: %w", source, category, err)
	}

	var items []NewsItem
	for i, item := range feed.Items {
		if i >= MaxNewsItems {
			break
		}

		// Extract image from multiple sources (enclosure, media:content, description <img>)
		imgURL := extractImageFromFeedItem(item)
		if imgURL == "" {
			imgURL = extractImgFromHTML(item.Description)
		}
		if imgURL == "" && item.Content != "" {
			imgURL = extractImgFromHTML(item.Content)
		}

		cleanDesc := stripTags(item.Description)

		newsItem := NewsItem{
			ID:          fmt.Sprintf("%s-%s-%d", strings.ToLower(strings.ReplaceAll(source, " ", "")), strings.ToLower(category), i),
			Title:       item.Title,
			Description: cleanDesc,
			Content:     item.Content,
			URL:         item.Link,
			ImageURL:    imgURL,
			SourceName:  source,
			Category:    category,
		}

		if item.PublishedParsed != nil {
			newsItem.PublishedAt = *item.PublishedParsed
		}

		if newsItem.Content == "" {
			newsItem.Content = cleanDesc
		}

		items = append(items, newsItem)
	}

	// Enrich items that have no image by scraping OG image from article pages
	enrichWithOGImages(items)

	return items, nil
}

// =========================================================================
// Image Extraction from RSS Feed Items
// =========================================================================

func extractImageFromFeedItem(item *gofeed.Item) string {
	if item.Image != nil && item.Image.URL != "" {
		return item.Image.URL
	}

	// Check enclosures (common in Detik, CNN, Republika RSS)
	for _, enc := range item.Enclosures {
		if strings.Contains(enc.Type, "image") && enc.URL != "" {
			return enc.URL
		}
	}

	// Check media:content extensions
	if item.Extensions != nil {
		if media, ok := item.Extensions["media"]; ok {
			if contents, ok := media["content"]; ok {
				for _, c := range contents {
					if url, ok := c.Attrs["url"]; ok && url != "" {
						return url
					}
				}
			}
			if thumbnails, ok := media["thumbnail"]; ok {
				for _, t := range thumbnails {
					if url, ok := t.Attrs["url"]; ok && url != "" {
						return url
					}
				}
			}
		}
	}

	return ""
}

// extractImgFromHTML extracts the first <img src="..."> from HTML string
func extractImgFromHTML(html string) string {
	if html == "" {
		return ""
	}
	re := regexp.MustCompile(`<img[^>]+src=["']([^"']+)["']`)
	matches := re.FindStringSubmatch(html)
	if len(matches) >= 2 {
		return matches[1]
	}
	return ""
}

// =========================================================================
// OG Image Scraper — fallback for items without images
// =========================================================================

// enrichWithOGImages concurrently scrapes OG images for items that have no image.
func enrichWithOGImages(items []NewsItem) {
	var wg sync.WaitGroup
	sem := make(chan struct{}, 5) // max 5 concurrent requests

	for i := range items {
		if items[i].ImageURL != "" {
			continue // already has an image
		}

		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			sem <- struct{}{}        // acquire
			defer func() { <-sem }() // release

			imgURL := scrapeOGImage(items[idx].URL)
			if imgURL != "" {
				items[idx].ImageURL = imgURL
			}
		}(i)
	}

	wg.Wait()
}

// scrapeOGImage fetches a URL and extracts the og:image meta tag.
// Uses full browser-like headers to bypass 403 blocks from Indonesian news sites.
func scrapeOGImage(pageURL string) string {
	if pageURL == "" {
		return ""
	}

	client := &http.Client{
		Timeout: 12 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			// Propagate headers on redirect
			for key, val := range via[0].Header {
				req.Header[key] = val
			}
			return nil
		},
	}

	req, err := http.NewRequest("GET", pageURL, nil)
	if err != nil {
		return ""
	}

	// Full browser-like headers to avoid 403 from news sites
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "id-ID,id;q=0.9,en-US;q=0.8,en;q=0.7")
	req.Header.Set("Accept-Encoding", "identity")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("Cache-Control", "max-age=0")

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[OG] Failed to fetch %s: %v", pageURL, err)
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Printf("[OG] Non-200 status %d for %s", resp.StatusCode, pageURL)
		return ""
	}

	// Read limited body (first 100KB should contain meta tags in <head>)
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 100*1024))
	if err != nil {
		return ""
	}
	body := string(bodyBytes)

	// Try og:image first
	ogImage := extractMetaContent(body, `property="og:image"`)
	if ogImage == "" {
		ogImage = extractMetaContent(body, `property='og:image'`)
	}
	if ogImage == "" {
		ogImage = extractMetaContent(body, `name="og:image"`)
	}
	// Try twitter:image as fallback
	if ogImage == "" {
		ogImage = extractMetaContent(body, `name="twitter:image"`)
	}
	if ogImage == "" {
		ogImage = extractMetaContent(body, `property="twitter:image"`)
	}

	// Last resort: find any large image in the HTML body
	if ogImage == "" {
		ogImage = extractImgFromHTML(body)
	}

	if ogImage != "" {
		log.Printf("[OG] ✅ Found image for %s", pageURL)
	} else {
		log.Printf("[OG] ❌ No image found for %s", pageURL)
	}

	return ogImage
}

// extractMetaContent extracts the content attribute from a meta tag matching the given attribute
func extractMetaContent(html string, attr string) string {
	idx := strings.Index(html, attr)
	if idx == -1 {
		return ""
	}

	// Find the surrounding <meta tag
	tagStart := strings.LastIndex(html[:idx], "<meta")
	if tagStart == -1 {
		tagStart = strings.LastIndex(html[:idx], "<META")
	}
	if tagStart == -1 {
		return ""
	}

	tagEnd := strings.Index(html[tagStart:], ">")
	if tagEnd == -1 {
		return ""
	}
	tag := html[tagStart : tagStart+tagEnd+1]

	// Extract content="..." value
	re := regexp.MustCompile(`content=["']([^"']+)["']`)
	matches := re.FindStringSubmatch(tag)
	if len(matches) >= 2 {
		return matches[1]
	}

	return ""
}

// =========================================================================
// Helpers
// =========================================================================

func stripTags(html string) string {
	for strings.Contains(html, "<") && strings.Contains(html, ">") {
		start := strings.Index(html, "<")
		end := strings.Index(html, ">")
		if start < end {
			html = html[:start] + html[end+1:]
		} else {
			break
		}
	}
	html = strings.TrimSpace(html)
	return html
}

// =========================================================================
// Source 2: NewsAPI
// =========================================================================

var newsAPICategories = map[string]string{
	"Nasional":      "general",
	"Ekonomi":       "business",
	"Politik":       "general",
	"Teknologi":     "technology",
	"Entertainment": "entertainment",
	"Olahraga":      "sports",
	"Internasional": "general",
}

func scrapeFromNewsAPI(category string) ([]NewsItem, error) {
	apiKey := os.Getenv("NEWSAPI_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("NEWSAPI_KEY is not set")
	}

	cat := newsAPICategories[category]
	if cat == "" {
		cat = "general"
	}

	url := fmt.Sprintf("https://newsapi.org/v2/top-headlines?country=id&category=%s&pageSize=%d&apiKey=%s",
		cat, MaxNewsItems, apiKey)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Status   string `json:"status"`
		Articles []struct {
			Source struct {
				Name string `json:"name"`
			} `json:"source"`
			Title       string `json:"title"`
			Description string `json:"description"`
			URL         string `json:"url"`
			URLToImage  string `json:"urlToImage"`
			Content     string `json:"content"`
			PublishedAt string `json:"publishedAt"`
		} `json:"articles"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	var items []NewsItem
	for i, article := range result.Articles {
		if i >= MaxNewsItems {
			break
		}
		pub, _ := time.Parse(time.RFC3339, article.PublishedAt)
		items = append(items, NewsItem{
			ID:          fmt.Sprintf("newsapi-%d", i),
			Title:       article.Title,
			Description: article.Description,
			Content:     article.Content,
			URL:         article.URL,
			ImageURL:    article.URLToImage,
			SourceName:  article.Source.Name,
			Category:    category,
			PublishedAt: pub,
		})
	}

	return items, nil
}

// =========================================================================
// Source 3: NewsDataHub
// =========================================================================

func scrapeFromNewsDataHub(category string) ([]NewsItem, error) {
	apiKey := os.Getenv("NEWSDATAHUB_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("NEWSDATAHUB_KEY not set")
	}

	cat := newsAPICategories[category]
	if cat == "" {
		cat = "general"
	}

	apiURL := fmt.Sprintf("https://api.newsdatahub.com/v1/news?country=id&category=%s&language=id&size=%d",
		cat, MaxNewsItems)

	req, _ := http.NewRequest("GET", apiURL, nil)
	req.Header.Set("X-Api-Key", apiKey)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Data []struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			Content     string `json:"content"`
			URL         string `json:"url"`
			ImageURL    string `json:"image_url"`
			Source      string `json:"source"`
			PubDate     string `json:"pub_date"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	var items []NewsItem
	for i, d := range result.Data {
		if i >= MaxNewsItems {
			break
		}
		pub, _ := time.Parse("2006-01-02 15:04:05", d.PubDate)
		items = append(items, NewsItem{
			ID:          fmt.Sprintf("ndh-%d", i),
			Title:       d.Title,
			Description: d.Description,
			Content:     d.Content,
			URL:         d.URL,
			ImageURL:    d.ImageURL,
			SourceName:  d.Source,
			Category:    category,
			PublishedAt: pub,
		})
	}

	return items, nil
}

// =========================================================================
// Keyword Prioritization
// =========================================================================

// MatchedKeyword returns the first keyword that matches the article title or description.
// Returns empty string if no keyword matches.
func MatchedKeyword(article NewsItem, keywords []string) string {
	title := strings.ToLower(article.Title)
	desc := strings.ToLower(article.Description)
	for _, kw := range keywords {
		kl := strings.ToLower(strings.TrimSpace(kw))
		if kl == "" {
			continue
		}
		if strings.Contains(title, kl) || strings.Contains(desc, kl) {
			return kw
		}
	}
	return ""
}

// PrioritizeByKeywords scores and sorts articles by keyword relevance.
// Articles whose *title* contains a keyword score +2; description match scores +1.
// Original order is preserved for equal-score items (stable sort).
func PrioritizeByKeywords(articles []NewsItem, keywords []string) ([]NewsItem, []string) {
	if len(keywords) == 0 {
		matched := make([]string, len(articles))
		return articles, matched
	}

	type scored struct {
		item           NewsItem
		score          int
		matchedKeyword string
	}

	items := make([]scored, len(articles))
	for i, article := range articles {
		score := 0
		matchedKw := ""
		title := strings.ToLower(article.Title)
		desc := strings.ToLower(article.Description)

		for _, kw := range keywords {
			kl := strings.ToLower(strings.TrimSpace(kw))
			if kl == "" {
				continue
			}
			if strings.Contains(title, kl) {
				score += 2
				if matchedKw == "" {
					matchedKw = kw
				}
			} else if strings.Contains(desc, kl) {
				score += 1
				if matchedKw == "" {
					matchedKw = kw
				}
			}
		}
		items[i] = scored{item: article, score: score, matchedKeyword: matchedKw}
	}

	sort.SliceStable(items, func(i, j int) bool {
		return items[i].score > items[j].score
	})

	matchedCount := 0
	result := make([]NewsItem, len(articles))
	matchedKeywords := make([]string, len(articles))
	for i, s := range items {
		result[i] = s.item
		matchedKeywords[i] = s.matchedKeyword
		if s.score > 0 {
			matchedCount++
		}
	}

	log.Printf("[Keywords] Prioritized %d articles — %d matched keywords", len(articles), matchedCount)
	return result, matchedKeywords
}

