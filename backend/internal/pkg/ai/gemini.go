package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"flashnews-api/internal/pkg/keymanager"

	"google.golang.org/genai"
)

type GeneratedScript struct {
	Title      string `json:"title"`
	Slide1Text string `json:"slide_1_text"`
	Slide2Text string `json:"slide_2_text"`
	Slide3Text string `json:"slide_3_text"`
}

// Provider managers - initialized lazily
var (
	geminiKM *keymanager.KeyManager
	groqKM   *keymanager.KeyManager
)

func getGeminiKM() *keymanager.KeyManager {
	if geminiKM == nil {
		keys := os.Getenv("GEMINI_API_KEYS")
		if keys == "" {
			keys = os.Getenv("GEMINI_API_KEY")
		}
		geminiKM = keymanager.New("Gemini", keys, 60*time.Second)
	}
	return geminiKM
}

func getGroqKM() *keymanager.KeyManager {
	if groqKM == nil {
		keys := os.Getenv("GROQ_API_KEYS")
		groqKM = keymanager.New("Groq", keys, 60*time.Second)
	}
	return groqKM
}

// getAIPrompt returns the system prompt for flash news script generation.
// style: "informal" (default viral/gaul) or "formal" (bahasa baku TV anchor)
func getAIPrompt(fullContent string, style string) string {
	if style == "formal" {
		return fmt.Sprintf(`Kamu adalah presenter berita profesional di stasiun televisi nasional Indonesia (seperti MetroTV atau CompasTV). Buatkan skrip video berita yang FORMAL, INFORMATIF, dan KREDIBEL berdasarkan berita berikut.

Berita: "%s"

=== STRUKTUR SKRIP FORMAL ===

SLIDE 1 — PEMBUKA KONTEKS (Context Opening)
- Awali dengan penanda waktu atau konteks yang jelas: "Terbaru," / "Hari ini," / "Dilaporkan," / "Berdasarkan informasi terkini,"
- Sebutkan fakta utama: peristiwa, pelaku utama, dan lokasi/waktu secara ringkas
- Gunakan struktur kalimat baku yang lugas dan padat
- TIDAK menggunakan bahasa gaul, slang, atau emoji
- Panjang: 20-28 kata

SLIDE 2 — DETAIL & DAMPAK (Detail & Impact)
- Jelaskan kronologi singkat atau latar belakang yang relevan
- Sertakan data, angka, atau kutipan resmi jika tersedia dari berita
- Gunakan kalimat informatif yang netral dan berimbang
- Panjang: 20-28 kata

SLIDE 3 — PENUTUP & TINDAK LANJUT (Closing & Follow-up)
- Sampaikan tindak lanjut, tuntutan, atau langkah selanjutnya yang relevan
- Akhiri dengan kalimat yang mendorong penonton mengikuti perkembangan berita
- Contoh penutup: "Perkembangan situasi ini akan terus dipantau." / "Tim kami akan melaporkan perkembangan selanjutnya."
- Panjang: 20-28 kata

=== ATURAN WAJIB ===
- Gunakan Bahasa Indonesia yang FORMAL, BAKU, dan PROFESIONAL — tidak ada bahasa gaul atau slang
- Setiap slide HARUS 20-28 kata
- Title harus informatif, jelas, dan faktual (bukan clickbait) — maksimal 15 kata
- TIDAK menggunakan emoji
- Nada NETRAL, INFORMATIF, dan BERIMBANG

Output HARUS berupa JSON murni tanpa markdown:
{
  "title": "Judul informatif dan faktual maksimal 15 kata",
  "slide_1_text": "Pembuka konteks formal (20-28 kata)",
  "slide_2_text": "Detail dan dampak informatif (20-28 kata)",
  "slide_3_text": "Penutup dan tindak lanjut (20-28 kata)"
}`, fullContent)
	}

	// Default: informal / viral style
	return fmt.Sprintf(`Kamu adalah kreator flash news viral di Indonesia. Buatkan skrip video flash news berdasarkan berita berikut menggunakan FLASH NEWS HOOK MATRIX.

Berita: "%s"

=== FLASH NEWS HOOK MATRIX ===

SLIDE 1 — PATTERN INTERRUPT + HOOK STRUCTURE (Stop Scroll)
- Wajib gunakan salah satu Pattern Interrupt di awal:
  "BARU SAJA…" / "DETIK-DETIK…" / "GILA SIH…" / "LU GAK BAKAL NYANGKA…" / "BREAKING…" / "INI BARU KEJADIAN…" / "TIBA-TIBA…" / "REKAMAN ASLINYA KELUAR…"
- Gunakan Hook Structure A atau B:
  A. Breaking → Shock → Open Loop: "BARU SAJA [kejadian], tapi yang bikin heboh itu [twist/open loop]…"
  B. Question → Tension → Reveal Delay: "Kenapa [kejadian]? Jawabannya gak sesimpel itu…"
- Sertakan Psychological Trigger: Urgency ("baru saja", "detik ini"), Shock ("gak masuk akal"), atau Fear ("kalau ini bener, dampaknya gila")
- WAJIB akhiri dengan open loop / cliffhanger yang memancing rasa penasaran
- Panjang: 18-25 kata

SLIDE 2 — CURIOSITY GAP + TENSION BUILD
- Lanjutkan open loop dari slide 1, tambahkan detail yang mengejutkan
- Gunakan salah satu Curiosity Gap phrase:
  "Tapi yang bikin kaget itu bukan itu…" / "Ada satu fakta yang baru kebongkar…" / "Dan ini bagian paling gilanya…" / "Ternyata ada kejadian sebelum ini…" / "Cuma sedikit orang yang sadar ini…"
- Sertakan Psychological Trigger: Mystery ("belum jelas penyebabnya"), Conflict ("versi A vs versi B"), atau Authority ("resmi dari…")
- WAJIB akhiri dengan pertanyaan retoris atau pernyataan yang menggantung
- Panjang: 18-25 kata

SLIDE 3 — REVEAL + POWER PHRASE + CALL TO ACTION
- Berikan insight/fakta penutup yang mengejutkan atau memantik diskusi
- Gunakan salah satu Power Phrase:
  "Simak sampai akhir" / "Lo harus tau ini" / "Menurut lo gimana?" / "Setuju gak?" / "Komentar pendapat lo" / "Share ke yang lain"
- Gunakan Hook Structure C, D, atau E:
  C. Statement → Contradiction: "Semua orang bilang [X], tapi faktanya…"
  D. Timeline Tease: "Awalnya biasa aja… sampai akhirnya…"
  E. Leak / Insider: "Info ini baru keluar dan belum banyak yang tau…"
- Panjang: 18-25 kata

=== CONTOH OUTPUT YANG BENAR ===
Slide 1: "🚨 BARU SAJA: [kejadian utama]—tapi yang bikin kaget, [twist/dampak mengejutkan]…"
Slide 2: "Ada satu fakta yang baru kebongkar: [detail mengejutkan]… dan ini belum jelas ujungnya."
Slide 3: "Ini pertanda [sesuatu penting]… atau cuma efek sementara? Menurut lo gimana? Komentar di bawah!"

=== ATURAN WAJIB ===
- Gunakan bahasa gaul/casual Indonesia yang natural (lo, gue, gak, dll)
- Setiap slide HARUS 18-25 kata
- Title harus provokatif/clickbait maksimal 20 kata
- JANGAN buat kalimat datar/informatif biasa — semua harus ada hook-nya
- Gunakan emoji yang relevan di awal slide (🚨⚡💥🔥😱)

Output HARUS berupa JSON murni tanpa markdown:
{
  "title": "Judul provokatif clickbait max 20 kata",
  "slide_1_text": "Pattern interrupt + breaking hook + open loop (18-25 kata)",
  "slide_2_text": "Curiosity gap + tension build + cliffhanger (18-25 kata)",
  "slide_3_text": "Reveal + power phrase + call to action (18-25 kata)"
}`, fullContent)
}

// parseScriptJSON extracts a GeneratedScript from raw AI text output
func parseScriptJSON(raw string) (*GeneratedScript, error) {
	text := strings.TrimSpace(raw)

	// Strip markdown code fences
	if strings.HasPrefix(text, "```json") {
		text = strings.TrimPrefix(text, "```json")
	}
	if strings.HasPrefix(text, "```") {
		text = strings.TrimPrefix(text, "```")
	}
	if strings.HasSuffix(text, "```") {
		text = strings.TrimSuffix(text, "```")
	}
	text = strings.TrimSpace(text)

	// Extract JSON object
	startIdx := strings.Index(text, "{")
	endIdx := strings.LastIndex(text, "}")
	if startIdx != -1 && endIdx != -1 && endIdx > startIdx {
		text = text[startIdx : endIdx+1]
	}

	var result GeneratedScript
	if err := json.Unmarshal([]byte(text), &result); err != nil {
		log.Printf("Raw AI Output: %s", text)
		return nil, fmt.Errorf("json parse error: %v", err)
	}

	return &result, nil
}

// =======================================
// Provider 1: Google Gemini
// =======================================

func generateWithGemini(fullContent string, style string) (*GeneratedScript, error) {
	km := getGeminiKM()
	if km.Count() == 0 {
		return nil, fmt.Errorf("no Gemini API keys configured")
	}

	prompt := getAIPrompt(fullContent, style)

	// Model rotation: try multiple models per key
	models := []string{"gemini-2.5-flash", "gemini-2.5-flash-lite", "gemini-3.5-flash", "gemini-2.0-flash", "gemini-2.0-flash-lite", "gemini-1.5-flash"}

	return keymanager.ExecuteWithRotation(km, func(apiKey string) (*GeneratedScript, error) {
		var lastErr error

		for _, modelName := range models {
			ctx := context.Background()
			client, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: apiKey})
			if err != nil {
				lastErr = err
				continue
			}

			resp, err := client.Models.GenerateContent(ctx, modelName, genai.Text(prompt), nil)
			if err != nil {
				if keymanager.IsRateLimitError(err) {
					log.Printf("[Gemini] Model %s rate limited, trying next model...", modelName)
					lastErr = err
					continue
				}
				lastErr = err
				continue
			}

			if resp == nil || len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil || len(resp.Candidates[0].Content.Parts) == 0 {
				lastErr = fmt.Errorf("empty response from %s", modelName)
				continue
			}

			textOutput := resp.Candidates[0].Content.Parts[0].Text
			if textOutput == "" {
				lastErr = fmt.Errorf("empty text from %s", modelName)
				continue
			}

			result, err := parseScriptJSON(textOutput)
			if err != nil {
				lastErr = err
				continue
			}

			log.Printf("[Gemini] ✅ Success with model %s, key ...%s", modelName, apiKey[max(0, len(apiKey)-6):])
			return result, nil
		}

		// All models failed for this key - wrap as rate limit so KeyManager rotates to next key
		return nil, fmt.Errorf("429 all models failed for this key: %v", lastErr)
	})
}

// =======================================
// Provider 2: Groq
// =======================================

type groqRequest struct {
	Model    string        `json:"model"`
	Messages []groqMessage `json:"messages"`
}

type groqMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type groqResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func generateWithGroq(fullContent string, style string) (*GeneratedScript, error) {
	km := getGroqKM()
	if km.Count() == 0 {
		return nil, fmt.Errorf("no Groq API keys configured")
	}

	prompt := getAIPrompt(fullContent, style)
	groqModels := []string{"llama-3.3-70b-versatile", "llama-3.1-8b-instant", "mixtral-8x7b-32768"}

	return keymanager.ExecuteWithRotation(km, func(apiKey string) (*GeneratedScript, error) {
		var lastErr error

		for _, model := range groqModels {
			reqBody := groqRequest{
				Model: model,
				Messages: []groqMessage{
					{Role: "user", Content: prompt},
				},
			}

			jsonBody, _ := json.Marshal(reqBody)
			req, err := http.NewRequest("POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewBuffer(jsonBody))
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
				log.Printf("[Groq] Model %s rate limited, trying next...", model)
				lastErr = fmt.Errorf("429 rate limit")
				continue
			}

			if resp.StatusCode != 200 {
				lastErr = fmt.Errorf("groq API error [%d]: %s", resp.StatusCode, string(body))
				continue
			}

			var groqResp groqResponse
			if err := json.Unmarshal(body, &groqResp); err != nil {
				lastErr = err
				continue
			}

			if groqResp.Error != nil {
				lastErr = fmt.Errorf("groq error: %s", groqResp.Error.Message)
				continue
			}

			if len(groqResp.Choices) == 0 {
				lastErr = fmt.Errorf("no choices in groq response")
				continue
			}

			result, err := parseScriptJSON(groqResp.Choices[0].Message.Content)
			if err != nil {
				lastErr = err
				continue
			}

			log.Printf("[Groq] ✅ Success with model %s, key ...%s", model, apiKey[max(0, len(apiKey)-6):])
			return result, nil
		}

		return nil, fmt.Errorf("429 all Groq models failed: %v", lastErr)
	})
}

// generateMetadataWithGroq generates metadata using Groq
func generateMetadataWithGroq(prompt string) (*MetadataResult, error) {
	km := getGroqKM()
	if km.Count() == 0 {
		return nil, fmt.Errorf("no Groq API keys configured")
	}

	groqModels := []string{"llama-3.3-70b-versatile", "llama-3.1-8b-instant", "mixtral-8x7b-32768"}

	return keymanager.ExecuteWithRotation(km, func(apiKey string) (*MetadataResult, error) {
		var lastErr error

		for _, model := range groqModels {
			reqBody := groqRequest{
				Model: model,
				Messages: []groqMessage{
					{Role: "user", Content: prompt},
				},
			}

			jsonBody, _ := json.Marshal(reqBody)
			req, err := http.NewRequest("POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewBuffer(jsonBody))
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
				log.Printf("[Groq] Metadata model %s rate limited, trying next...", model)
				lastErr = fmt.Errorf("429 rate limit")
				continue
			}

			if resp.StatusCode != 200 {
				lastErr = fmt.Errorf("groq API error [%d]: %s", resp.StatusCode, string(body))
				continue
			}

			var groqResp groqResponse
			if err := json.Unmarshal(body, &groqResp); err != nil {
				lastErr = err
				continue
			}

			if groqResp.Error != nil {
				lastErr = fmt.Errorf("groq error: %s", groqResp.Error.Message)
				continue
			}

			if len(groqResp.Choices) == 0 {
				lastErr = fmt.Errorf("no choices in groq response")
				continue
			}

			text := strings.TrimSpace(groqResp.Choices[0].Message.Content)
			text = stripCodeFences(text)

			var result MetadataResult
			if err := json.Unmarshal([]byte(text), &result); err != nil {
				lastErr = fmt.Errorf("json parse error: %v (raw: %s)", err, text)
				continue
			}

			log.Printf("[Groq] ✅ Metadata generated with model %s, key ...%s", model, apiKey[max(0, len(apiKey)-6):])
			return &result, nil
		}

		return nil, fmt.Errorf("429 all Groq models failed for metadata: %v", lastErr)
	})
}

// =======================================
// Helpers
// =======================================

// stripCodeFences removes markdown code fences and extracts JSON object from text
func stripCodeFences(text string) string {
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "```json") {
		text = strings.TrimPrefix(text, "```json")
	}
	if strings.HasPrefix(text, "```") {
		text = strings.TrimPrefix(text, "```")
	}
	if strings.HasSuffix(text, "```") {
		text = strings.TrimSuffix(text, "```")
	}
	text = strings.TrimSpace(text)

	startIdx := strings.Index(text, "{")
	endIdx := strings.LastIndex(text, "}")
	if startIdx != -1 && endIdx != -1 && endIdx > startIdx {
		text = text[startIdx : endIdx+1]
	}
	return text
}

// =======================================
// Configurable Provider Cascade
// =======================================

// getProviderOrder returns the configured provider cascade order
func getProviderOrder() []string {
	order := os.Getenv("AI_PROVIDER_ORDER")
	if order == "" {
		return []string{"groq", "mistral", "openai", "gemini"}
	}
	var providers []string
	for _, p := range strings.Split(order, ",") {
		p = strings.TrimSpace(strings.ToLower(p))
		if p != "" {
			providers = append(providers, p)
		}
	}
	if len(providers) == 0 {
		return []string{"groq", "mistral", "openai", "gemini"}
	}
	return providers
}

// scriptGenerator is a function that generates a script from a provider
type scriptGenerator func(string) (*GeneratedScript, error)

// MetadataResult holds AI-generated description and hashtags
type MetadataResult struct {
	Description string `json:"description"`
	Hashtags    string `json:"hashtags"`
}

// GenerateNewsScript cascades through configured providers to generate a news script.
// style: "informal" (default viral/gaul with Hook Matrix) or "formal" (bahasa baku TV anchor)
func GenerateNewsScript(fullContent string, style string) (*GeneratedScript, error) {
	if style == "" {
		style = "informal"
	}
	providers := getProviderOrder()

	// Wrap provider functions to bind the style argument
	generators := map[string]scriptGenerator{
		"groq":    func(c string) (*GeneratedScript, error) { return generateWithGroq(c, style) },
		"mistral": func(c string) (*GeneratedScript, error) { return generateWithMistral(c, style) },
		"openai":  func(c string) (*GeneratedScript, error) { return generateWithOpenAI(c, style) },
		"gemini":  func(c string) (*GeneratedScript, error) { return generateWithGemini(c, style) },
	}

	var lastErr error
	for _, provider := range providers {
		gen, exists := generators[provider]
		if !exists {
			continue
		}

		log.Printf("[AI] Trying %s for script generation (style=%s)...", provider, style)
		result, err := gen(fullContent)
		if err != nil {
			log.Printf("[AI] %s failed: %v", provider, err)
			lastErr = err
			continue
		}
		log.Printf("[AI] ✅ Script generated by %s (style=%s)", provider, style)
		return result, nil
	}

	return nil, fmt.Errorf("all AI providers failed: %v", lastErr)
}

// getMetadataPrompt builds the metadata generation prompt
func getMetadataPrompt(title, slide1, slide2, slide3, category, sourceName, articleURL string) string {
	return fmt.Sprintf(`Buatkan metadata untuk YouTube Shorts berdasarkan konten berita berikut.

Judul: "%s"
Slide 1: "%s"
Slide 2: "%s"
Slide 3: "%s"
Kategori: "%s"
Sumber Berita: "%s"
Link Artikel: "%s"

Output HARUS berupa JSON murni tanpa markdown:
{
  "description": "Deskripsi informatif 5-7 kalimat yang menjelaskan konteks lengkap berita ini. Kalimat pertama harus menarik perhatian dan memancing rasa penasaran. Kalimat kedua dan ketiga menjelaskan latar belakang dan kronologi kejadian. Kalimat keempat dan kelima menjelaskan dampak, reaksi pihak terkait, atau perkembangan terbaru. Kalimat keenam mengajak penonton berdiskusi atau menonton sampai habis. Gunakan bahasa Indonesia yang engaging, informatif, dan mudah dipahami. JANGAN menyebutkan sumber berita di dalam deskripsi ini.",
  "hashtags": "#hashtag1 #hashtag2 #hashtag3 #hashtag4 #hashtag5 (5-8 hashtag relevan dengan topik berita, termasuk #shorts #fyp)"
}`, title, slide1, slide2, slide3, category, sourceName, articleURL)
}

// GenerateMetadata cascades through configured providers for metadata generation
func GenerateMetadata(title string, slide1 string, slide2 string, slide3 string, category string, sourceName string, articleURL string) (*MetadataResult, error) {
	prompt := getMetadataPrompt(title, slide1, slide2, slide3, category, sourceName, articleURL)
	providers := getProviderOrder()

	type metadataGen func(string) (*MetadataResult, error)
	generators := map[string]metadataGen{
		"groq":    generateMetadataWithGroq,
		"mistral": generateMetadataWithMistral,
		"openai":  generateMetadataWithOpenAI,
		// gemini uses a different flow — not used for metadata
	}

	var lastErr error
	for _, provider := range providers {
		gen, exists := generators[provider]
		if !exists {
			continue
		}

		log.Printf("[AI] Trying %s for metadata...", provider)
		result, err := gen(prompt)
		if err != nil {
			log.Printf("[AI] %s metadata failed: %v", provider, err)
			lastErr = err
			continue
		}
		log.Printf("[AI] ✅ Metadata generated by %s", provider)
		return result, nil
	}

	return nil, fmt.Errorf("all AI providers failed for metadata: %v", lastErr)
}

// =======================================
// Provider Info (for settings UI)
// =======================================

// ProviderInfo holds status information for an AI provider
type ProviderInfo struct {
	Name     string `json:"name"`
	KeyCount int    `json:"key_count"`
	Active   bool   `json:"active"`
}

// GetProviderInfo returns the status of all configured AI providers
func GetProviderInfo() []ProviderInfo {
	return []ProviderInfo{
		{Name: "groq", KeyCount: getGroqKM().Count(), Active: getGroqKM().Count() > 0},
		{Name: "mistral", KeyCount: getMistralKM().Count(), Active: getMistralKM().Count() > 0},
		{Name: "openai", KeyCount: getOpenAIKM().Count(), Active: getOpenAIKM().Count() > 0},
		{Name: "gemini", KeyCount: getGeminiKM().Count(), Active: getGeminiKM().Count() > 0},
	}
}

// GetProviderOrder returns the current cascade order
func GetProviderOrder() []string {
	return getProviderOrder()
}

// GenerateRawText generates plain text content using Groq (Gemini reserved for TTS)
func GenerateRawText(prompt string) (string, error) {
	km := getGroqKM()
	if km.Count() == 0 {
		return "", fmt.Errorf("no Groq API keys configured")
	}

	groqModels := []string{"llama-3.3-70b-versatile", "llama-3.1-8b-instant"}

	return keymanager.ExecuteWithRotation(km, func(apiKey string) (string, error) {
		var lastErr error

		for _, model := range groqModels {
			reqBody := groqRequest{
				Model: model,
				Messages: []groqMessage{
					{Role: "user", Content: prompt},
				},
			}

			jsonBody, _ := json.Marshal(reqBody)
			req, err := http.NewRequest("POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewBuffer(jsonBody))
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
				lastErr = fmt.Errorf("429 rate limit")
				continue
			}

			if resp.StatusCode != 200 {
				lastErr = fmt.Errorf("groq API error [%d]: %s", resp.StatusCode, string(body))
				continue
			}

			var groqResp groqResponse
			if err := json.Unmarshal(body, &groqResp); err != nil {
				lastErr = err
				continue
			}

			if len(groqResp.Choices) == 0 {
				lastErr = fmt.Errorf("no choices")
				continue
			}

			text := strings.TrimSpace(groqResp.Choices[0].Message.Content)
			text = strings.Trim(text, `"`)

			log.Printf("[Groq] ✅ RawText generated with model %s", model)
			return text, nil
		}

		return "", fmt.Errorf("429 all Groq models failed for raw text: %v", lastErr)
	})
}

// =======================================
// Trending Keywords Generator
// =======================================

// GenerateTrendingKeywords uses the AI to suggest currently trending news keywords in Indonesia
func GenerateTrendingKeywords() ([]string, error) {
	prompt := `Berikan daftar 15 kata kunci berita yang sedang trending di Indonesia saat ini.
Fokus pada topik seperti: politik, kriminal, bencana alam, ekonomi, sosial, hukum.
Output HANYA berupa JSON array string tanpa penjelasan tambahan, contoh:
["korupsi","banjir","gempa","pilkada","inflasi","BBM","hukuman","sidang","bencana","artis","viral","kecelakaan","demo","pemerintah","investasi"]
Berikan kata kunci dalam Bahasa Indonesia, lowercase, tanpa spasi berlebihan.`

	raw, err := GenerateRawText(prompt)
	if err != nil {
		return nil, fmt.Errorf("AI trending keywords failed: %v", err)
	}

	// Extract JSON array from response
	raw = strings.TrimSpace(raw)
	startIdx := strings.Index(raw, "[")
	endIdx := strings.LastIndex(raw, "]")
	if startIdx == -1 || endIdx == -1 || endIdx <= startIdx {
		return nil, fmt.Errorf("could not parse trending keywords JSON array")
	}
	raw = raw[startIdx : endIdx+1]

	var keywords []string
	if err := json.Unmarshal([]byte(raw), &keywords); err != nil {
		return nil, fmt.Errorf("JSON parse error for trending keywords: %v", err)
	}

	// Sanitize: lowercase, trim, remove empty
	var cleaned []string
	for _, k := range keywords {
		k = strings.ToLower(strings.TrimSpace(k))
		if k != "" {
			cleaned = append(cleaned, k)
		}
	}

	log.Printf("[AI] ✅ Generated %d trending keywords", len(cleaned))
	return cleaned, nil
}

// GenerateDuplicatedContent clones the writing structure, tone, and formatting of a reference script for a new topic.
func GenerateDuplicatedContent(referenceContent, newTopic string) (*GeneratedScript, error) {
	km := getGeminiKM()
	if km.Count() == 0 {
		return nil, fmt.Errorf("no Gemini API keys configured")
	}

	prompt := fmt.Sprintf(`Kamu adalah pakar copywriting video pendek (Shorts/Reels/TikTok). Tugasmu adalah menduplikasi struktur, gaya bahasa, tone, ritme, panjang kalimat, dan pemosisian hook dari konten referensi berikut untuk membuat konten baru yang sama persis strukturnya namun membahas topik baru.

=== KONTEN REFERENSI ===
%s

=== TOPIK / KONTEN BARU ===
%s

=== INSTRUKSI WAJIB ===
1. Analisis konten referensi: perhatikan pola kalimatnya, gaya bahasa (formal/informal/gaul), letak informasi penting, tanda baca, serta pembagian slide.
2. Buat skrip baru tentang Topik Baru dengan meniru 100%% gaya tulisan dan struktur dari konten referensi. Buat skrip dalam 3 slide berita pendek.
3. Struktur output harus berupa JSON murni dengan skema di bawah ini. Harap petakan bagian-bagian script baru ke field 'title', 'slide_1_text', 'slide_2_text', dan 'slide_3_text'.

Output HARUS berupa JSON murni tanpa markdown:
{
  "title": "Judul konten baru yang senada dengan referensi (maksimal 15 kata)",
  "slide_1_text": "Slide 1 konten baru, menduplikasi struktur Slide 1 referensi (18-25 kata)",
  "slide_2_text": "Slide 2 konten baru, menduplikasi struktur Slide 2 referensi (18-25 kata)",
  "slide_3_text": "Slide 3 konten baru, menduplikasi struktur Slide 3 referensi (18-25 kata)"
}`, referenceContent, newTopic)

	models := []string{"gemini-2.5-flash", "gemini-2.5-flash-lite", "gemini-3.5-flash", "gemini-2.0-flash", "gemini-1.5-flash"}
	return keymanager.ExecuteWithRotation(km, func(apiKey string) (*GeneratedScript, error) {
		var lastErr error
		for _, modelName := range models {
			ctx := context.Background()
			client, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: apiKey})
			if err != nil {
				lastErr = err
				continue
			}
			resp, err := client.Models.GenerateContent(ctx, modelName, genai.Text(prompt), nil)
			if err != nil {
				lastErr = err
				continue
			}
			if resp == nil || len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil || len(resp.Candidates[0].Content.Parts) == 0 {
				lastErr = fmt.Errorf("empty response")
				continue
			}
			textOutput := resp.Candidates[0].Content.Parts[0].Text
			if textOutput == "" {
				lastErr = fmt.Errorf("empty text")
				continue
			}

			result, err := parseScriptJSON(textOutput)
			if err != nil {
				lastErr = err
				continue
			}
			return result, nil
		}
		return nil, fmt.Errorf("all models failed: %v", lastErr)
	})
}

// AnalyzeViralContent generates an in-depth AI analysis of why a YouTube video/short went viral.
func AnalyzeViralContent(title, channel, views, description, tags string) (string, error) {
	km := getGeminiKM()
	if km.Count() == 0 {
		return "", fmt.Errorf("no Gemini API keys configured")
	}

	prompt := fmt.Sprintf(`Tolong lakukan analisis yang mendalam dan tajam mengenai alasan mengapa video/short berikut bisa viral dan ramai ditonton.

Informasi Video:
- Judul: %s
- Channel: %s
- Views: %s
- Tag: %s
- Deskripsi: %s

Tolong tuliskan analisis komprehensif dalam Bahasa Indonesia menggunakan format Markdown yang rapi dengan poin-poin berikut:
1. **Analisis Hook & Judul**: Mengapa judulnya menarik minat penonton?
2. **Psikologi & Relevansi Konten**: Apa aspek emosi (rasa penasaran, kemarahan, kekaguman, hiburan) yang dimainkan? Siapa target audiensnya?
3. **Format & Visual (Shorts)**: Mengapa format visual dan durasi short ini efektif bagi penonton?
4. **Strategi Hashtag & SEO**: Bagaimana tag/hashtag memengaruhi sebaran algoritma?
5. **Rekomendasi Duplikasi**: Langkah taktis apa yang bisa kita ambil jika ingin menduplikasi formula sukses dari konten ini?

Berikan respon langsung dalam format Markdown tanpa membungkusnya dalam kode blok JSON.`, title, channel, views, tags, description)

	models := []string{"gemini-2.5-flash", "gemini-2.5-flash-lite", "gemini-3.5-flash", "gemini-2.0-flash", "gemini-1.5-flash"}
	return keymanager.ExecuteWithRotation(km, func(apiKey string) (string, error) {
		var lastErr error
		for _, modelName := range models {
			ctx := context.Background()
			client, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: apiKey})
			if err != nil {
				lastErr = err
				continue
			}
			resp, err := client.Models.GenerateContent(ctx, modelName, genai.Text(prompt), nil)
			if err != nil {
				lastErr = err
				continue
			}
			if resp == nil || len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil || len(resp.Candidates[0].Content.Parts) == 0 {
				lastErr = fmt.Errorf("empty response")
				continue
			}
			textOutput := resp.Candidates[0].Content.Parts[0].Text
			if textOutput == "" {
				lastErr = fmt.Errorf("empty text")
				continue
			}
			return textOutput, nil
		}
		return "", fmt.Errorf("all models failed: %v", lastErr)
	})
}

