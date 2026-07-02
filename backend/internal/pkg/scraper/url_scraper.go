package scraper

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// ScrapeFromURL fetches a news article from any URL and extracts its content.
// It uses OG meta tags for title/description/image and then extracts body paragraphs.
// Returns a NewsItem compatible with the rest of the pipeline.
func ScrapeFromURL(articleURL string) (*NewsItem, error) {
	if articleURL == "" {
		return nil, fmt.Errorf("URL tidak boleh kosong")
	}

	client := &http.Client{
		Timeout: 20 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			for key, val := range via[0].Header {
				req.Header[key] = val
			}
			return nil
		},
	}

	req, err := http.NewRequest("GET", articleURL, nil)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat request: %v", err)
	}

	// Full browser-like headers to bypass 403 from Indonesian news sites
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "id-ID,id;q=0.9,en-US;q=0.8,en;q=0.7")
	req.Header.Set("Accept-Encoding", "identity")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Upgrade-Insecure-Requests", "1")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gagal mengakses URL: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("server mengembalikan HTTP %d untuk URL: %s", resp.StatusCode, articleURL)
	}

	// Read up to 500KB (enough for most news articles)
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 500*1024))
	if err != nil {
		return nil, fmt.Errorf("gagal membaca response body: %v", err)
	}
	body := string(bodyBytes)

	// ── Extract OG / Meta tags ──
	title := extractURLMetaContent(body, `property="og:title"`)
	if title == "" {
		title = extractURLMetaContent(body, `property='og:title'`)
	}
	if title == "" {
		title = extractURLMetaContent(body, `name="og:title"`)
	}
	if title == "" {
		title = extractHTMLTitle(body)
	}

	description := extractURLMetaContent(body, `property="og:description"`)
	if description == "" {
		description = extractURLMetaContent(body, `name="description"`)
	}
	if description == "" {
		description = extractURLMetaContent(body, `property='og:description'`)
	}

	imageURL := extractURLMetaContent(body, `property="og:image"`)
	if imageURL == "" {
		imageURL = extractURLMetaContent(body, `property='og:image'`)
	}
	if imageURL == "" {
		imageURL = extractURLMetaContent(body, `name="twitter:image"`)
	}
	if imageURL == "" {
		imageURL = extractURLMetaContent(body, `property="twitter:image"`)
	}

	publishedAt := extractURLMetaContent(body, `property="article:published_time"`)
	sourceName := extractURLMetaContent(body, `property="og:site_name"`)
	if sourceName == "" {
		sourceName = extractDomainName(articleURL)
	}

	// ── Extract article body paragraphs ──
	articleContent := extractArticleBody(body)
	if articleContent == "" {
		articleContent = description
	}

	if title == "" {
		return nil, fmt.Errorf("tidak bisa mengekstrak judul dari URL ini. Pastikan URL adalah halaman artikel berita yang valid")
	}

	// Parse published time
	var pubTime time.Time
	if publishedAt != "" {
		if t, err := time.Parse(time.RFC3339, publishedAt); err == nil {
			pubTime = t
		}
	}
	if pubTime.IsZero() {
		pubTime = time.Now()
	}

	item := &NewsItem{
		ID:          fmt.Sprintf("url-%d", time.Now().UnixMilli()),
		Title:       strings.TrimSpace(title),
		Description: strings.TrimSpace(description),
		Content:     strings.TrimSpace(articleContent),
		URL:         articleURL,
		ImageURL:    strings.TrimSpace(imageURL),
		SourceName:  sourceName,
		Category:    "Kustom",
		PublishedAt: pubTime,
	}

	if item.Content == "" {
		item.Content = item.Description
	}

	log.Printf("[URLScraper] ✅ Scraped from %s: %s (img: %v)", articleURL, truncate(item.Title, 60), imageURL != "")
	return item, nil
}

// extractURLMetaContent extracts the content attribute from a meta tag matching the given attribute string.
func extractURLMetaContent(html string, attr string) string {
	idx := strings.Index(html, attr)
	if idx == -1 {
		return ""
	}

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

	re := regexp.MustCompile(`content=["']([^"']+)["']`)
	matches := re.FindStringSubmatch(tag)
	if len(matches) >= 2 {
		return matches[1]
	}
	return ""
}

// extractHTMLTitle extracts the <title> tag content.
func extractHTMLTitle(html string) string {
	re := regexp.MustCompile(`(?i)<title[^>]*>(.*?)</title>`)
	matches := re.FindStringSubmatch(html)
	if len(matches) >= 2 {
		t := stripURLTags(matches[1])
		// Remove common suffixes like " | Kompas.com" or " - Detik"
		if idx := strings.LastIndex(t, " | "); idx > 10 {
			t = t[:idx]
		} else if idx := strings.LastIndex(t, " - "); idx > 10 {
			t = t[:idx]
		}
		return strings.TrimSpace(t)
	}
	return ""
}

// extractArticleBody extracts the main body text from common Indonesian news article structures.
func extractArticleBody(html string) string {
	// Try common article content containers
	containers := []struct{ open, close string }{
		{`class="detail__body`, `</article>`},
		{`class="read__content`, `</div>`},
		{`class="article-content`, `</article>`},
		{`itemprop="articleBody"`, `</article>`},
		{`class="content-detail`, `</div>`},
		{`class="detail-text`, `</div>`},
		{`<article`, `</article>`},
	}

	for _, c := range containers {
		startIdx := strings.Index(html, c.open)
		if startIdx == -1 {
			continue
		}
		endIdx := strings.Index(html[startIdx:], c.close)
		if endIdx == -1 {
			continue
		}
		section := html[startIdx : startIdx+endIdx]
		text := extractParagraphs(section)
		if len(text) > 100 {
			return text
		}
	}

	// Fallback: extract all paragraphs from body
	return extractParagraphs(html)
}

// extractParagraphs extracts text from <p> tags, strips HTML, and joins them.
func extractParagraphs(html string) string {
	re := regexp.MustCompile(`(?i)<p[^>]*>(.*?)</p>`)
	matches := re.FindAllStringSubmatch(html, 50)

	var parts []string
	for _, m := range matches {
		if len(m) >= 2 {
			text := stripURLTags(m[1])
			text = strings.TrimSpace(text)
			// Skip short / boilerplate paragraphs
			if len(text) > 30 {
				parts = append(parts, text)
			}
		}
	}

	return strings.Join(parts, " ")
}

// stripURLTags removes HTML tags from a string.
func stripURLTags(html string) string {
	re := regexp.MustCompile(`<[^>]+>`)
	result := re.ReplaceAllString(html, " ")
	// Collapse whitespace
	spaceRe := regexp.MustCompile(`\s+`)
	result = spaceRe.ReplaceAllString(result, " ")
	// Decode common HTML entities
	result = strings.ReplaceAll(result, "&amp;", "&")
	result = strings.ReplaceAll(result, "&lt;", "<")
	result = strings.ReplaceAll(result, "&gt;", ">")
	result = strings.ReplaceAll(result, "&quot;", "\"")
	result = strings.ReplaceAll(result, "&#39;", "'")
	result = strings.ReplaceAll(result, "&nbsp;", " ")
	return strings.TrimSpace(result)
}

// extractDomainName extracts a clean domain name from a URL.
func extractDomainName(rawURL string) string {
	// Remove protocol
	u := rawURL
	u = strings.TrimPrefix(u, "https://")
	u = strings.TrimPrefix(u, "http://")
	u = strings.TrimPrefix(u, "www.")

	// Take only the host part
	if idx := strings.Index(u, "/"); idx != -1 {
		u = u[:idx]
	}

	// Capitalize first letter
	if len(u) > 0 {
		return strings.ToUpper(string(u[0])) + u[1:]
	}
	return u
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
