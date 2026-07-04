package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"flashnews-api/internal/pkg/keymanager"

	"google.golang.org/genai"
)

type SportsPackage struct {
	Ringkasan      SportsRingkasan `json:"ringkasan"`
	IdeKonten      string          `json:"ide_konten"`
	Hook           string          `json:"hook"`
	Script         string          `json:"script"`
	Storyboard     []SportsScene   `json:"storyboard"`
	NegativePrompt string          `json:"negative_prompt"`
	Subtitles      []string        `json:"subtitles"`
	JudulSEO       []string        `json:"judul_seo"`
	JudulClickable []string        `json:"judul_clickable"`
	Deskripsi      string          `json:"deskripsi"`
	Caption        string          `json:"caption"`
	Hashtags       []string        `json:"hashtags"`
	PinComment     string          `json:"pin_comment"`
}

type SportsRingkasan struct {
	IntiBerita   string `json:"inti_berita"`
	KonflikUtama string `json:"konflik_utama"`
	TokohUtama   string `json:"tokoh_utama"`
	FaktaMenarik string `json:"fakta_menarik"`
	DampakBerita string `json:"dampak_berita"`
	FaktaUnik    string `json:"fakta_unik"`
	AngleMenarik string `json:"angle_menarik"`
}

type SportsScene struct {
	SceneNum      int    `json:"scene_num"`
	Durasi        string `json:"durasi"`
	Narasi        string `json:"narasi"`
	PromptGambar  string `json:"prompt_gambar"`
	PromptAnimasi string `json:"prompt_animasi"`
}

func getSportsPrompt(content string) string {
	return fmt.Sprintf(`Kamu adalah seorang Content Strategist, Script Writer, dan AI Prompt Engineer profesional yang memiliki spesialisasi membuat konten YouTube Shorts bertema olahraga, khususnya sepak bola.
Tujuan utama bukan sekadar merangkum berita, tetapi mengubah berita menjadi sebuah cerita yang menarik sehingga penonton bertahan menonton hingga akhir (high retention) dan terdorong untuk berkomentar (high engagement).

Berdasarkan berita berikut:
"%s"

Lakukan analisis mendalam dan buatlah seluruh paket produksi YouTube Shorts sesuai dengan panduan Creative Director berikut:
- Target Audience: 18-35 tahun
- Emosi: Tegang, Penasaran, Kompetitif
- Sound effect/BGM: Epic Sport, Whoosh, Impact, Crowd Cheer
- Gaya Visual: Modern Sports Anime (Blue Lock atau Ao Ashi inspired), High Contrast, Saturated

Output HARUS berupa JSON murni yang sesuai dengan skema JSON berikut tanpa menyertakan block code markdown (JANGAN gunakan '''json atau sejenisnya di output Anda, berikan JSON mentah saja):

{
  "ringkasan": {
    "inti_berita": "[Ringkasan inti berita secara singkat]",
    "konflik_utama": "[Konflik utama dalam berita]",
    "tokoh_utama": "[Tokoh utama]",
    "fakta_menarik": "[Fakta menarik]",
    "dampak_berita": "[Dampak berita]",
    "fakta_unik": "[Fakta unik]",
    "angle_menarik": "[Angle pembahasan yang paling menarik]"
  },
  "ide_konten": "[Ide konten singkat yang unik]",
  "hook": "[Hook yang menarik dan membuat orang berhenti scroll, maksimal 15 kata]",
  "script": "[Script YouTube Shorts dengan durasi 30-45 detik. Gunakan bahasa Indonesia natural, informal, tidak kaku, kalimat pendek-pendek]",
  "storyboard": [
    {
      "scene_num": 1,
      "durasi": "[Durasi scene, wajib berkisar antara 4s sampai 5s]",
      "narasi": "[Narasi voiceover untuk scene ini. Harus menarik, catchy, dan informatif]",
      "prompt_gambar": "Modern Sports Anime Illustration, Semi Realistic Anime, [deskripsi visual spesifik dan unik untuk scene ini tanpa logo jersey/FIFA resmi, gunakan fictional uniform], Cinematic Lighting, Expressive Eyes, Dynamic Football Atmosphere, Ultra Detailed, Anime Key Visual, Masterpiece, Vertical 9:16, original illustration, fictional football uniform, no official logo, no FIFA logo, no sponsor logo, no watermark",
      "prompt_animasi": "[Deskripsi gerakan animasi scene meliputi gerakan karakter, gerakan kamera (seperti Slow Push In, Tracking Shot, Orbit, Crane Up, Dolly In), ekspresi tegang/penasaran/kompetitif, angin bertiup, lighting dramatis, crowd cheer/reaksi penonton]"
    }
  ],
  "negative_prompt": "official FIFA logo, official national team crest, sponsor logo, Nike, Adidas, Puma, Umbro, watermark, text, letters, subtitle, TV graphics, scoreboard text, copyright logo, blurry, bad anatomy, extra fingers, duplicate person, low quality, Pixar, Disney, 3D render",
  "subtitles": [
    "[Subtitle baris 1, max 6 kata]",
    "[Subtitle baris 2, max 6 kata]"
  ],
  "judul_seo": [
    "[Judul SEO 1]",
    "[Judul SEO 2]",
    "[Judul SEO 3]",
    "[Judul SEO 4]",
    "[Judul SEO 5]"
  ],
  "judul_clickable": [
    "[Judul Clickable 1]",
    "[Judul Clickable 2]",
    "[Judul Clickable 3]",
    "[Judul Clickable 4]",
    "[Judul Clickable 5]"
  ],
  "deskripsi": "[Deskripsi YouTube SEO Friendly yang informatif]",
  "caption": "[Caption pendek untuk media sosial]",
  "hashtags": [
    "#hashtag1",
    "#hashtag2",
    "#hashtag3",
    "#hashtag4",
    "#hashtag5",
    "#shorts",
    "#fyp"
  ],
  "pin_comment": "[Komentar yang disematkan di kolom komentar untuk memancing diskusi/debat penonton olahraga secara kompetitif]"
}

PANDUAN PENTING VOICE OVER & STORYBOARD (WAJIB DIPATUHI):
1. ALUR CERITA KONTINU & RUNTUT (SCENE 1-8 NYAMBUNG):
   - Narasi voice over dari Scene 1 sampai Scene 8 HARUS membentuk satu kesatuan cerita yang utuh, runtut, kronologis, dan mengalir secara natural dari awal hingga akhir berita.
   - JANGAN membuat narasi tiap scene berdiri sendiri atau terputus. Pembacaan dari scene ke scene harus terasa seperti sebuah cerita panjang yang dibaca secara menyambung tanpa jeda janggal.
   - Scene 1 memulai dengan Hook kontroversial yang menarik perhatian. Scene 2-7 menyajikan fakta-fakta, kutipan, dan konflik berita secara berurutan sesuai alur berita asli. Scene 8 memberikan kesimpulan yang klimaks serta ajakan interaksi (call to action).
2. DURASI VOICE OVER YANG LEBIH PANJANG (6-8 DETIK PER SCENE):
   - Ubah narasi voice over menjadi lebih panjang dan berbobot. Setiap scene wajib memiliki durasi antara 6 hingga 8 detik (misal: "6s", "7s", "8s").
   - Tulis teks narasi per scene sepanjang 18 hingga 25 kata agar durasi pembacaan pas berkisar antara 6 sampai 8 detik. Pastikan tidak ada scene yang kosong atau terlalu singkat.
3. GAYA BAHASA SEPAK BOLA YANG MEMIKAT & CATCHY:
   - Gunakan bahasa Indonesia informal/gaul khas pecinta sepak bola Indonesia yang penuh drama, ketegangan, antusiasme tinggi, dan berenergi. Gunakan ungkapan dramatis untuk menjaga antusiasme penonton.
4. PROMPT GAMBAR YANG BERBEDA & UNIK DI TIAP SCENE (ANTI-DUPLIKASI):
   - JANGAN PERNAH menduplikasi deskripsi gambar antar scene. Setiap scene harus menggambarkan aksi visual yang berbeda secara kronologis sesuai dengan apa yang sedang dinarasikan di scene tersebut.
5. ATURAN HAK CIPTA VISUAL:
   - JANGAN sebutkan merek jersey (Nike, Adidas, dll) atau nama federasi FIFA/UEFA di prompt gambar. Tokoh terkenal sepakbola harus ditulis terinspirasi olehnya (misal: "fictional player inspired by Cristiano Ronaldo, wearing fictional uniform").
   - Pastikan prompt gambar selalu berorientasi vertikal 9:16 dan bernuansa anime modern (Blue Lock atau Ao Ashi inspired).
6. Hasilkan tepat 8 scene dalam storyboard.
`, content)
}

func generateSportsWithGroq(content string) (*SportsPackage, error) {
	km := getGroqKM()
	if km.Count() == 0 {
		return nil, fmt.Errorf("no Groq API keys configured")
	}

	prompt := getSportsPrompt(content)
	groqModels := []string{"llama-3.3-70b-versatile", "llama-3.1-8b-instant"}

	return keymanager.ExecuteWithRotation(km, func(apiKey string) (*SportsPackage, error) {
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

			client := &http.Client{Timeout: 45 * time.Second}
			resp, err := client.Do(req)
			if err != nil {
				lastErr = err
				continue
			}
			defer resp.Body.Close()

			body, _ := io.ReadAll(resp.Body)

			if resp.StatusCode == 429 {
				log.Printf("[Groq-Sports] Model %s rate limited, trying next...", model)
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

			text := stripCodeFences(groqResp.Choices[0].Message.Content)
			var result SportsPackage
			if err := json.Unmarshal([]byte(text), &result); err != nil {
				lastErr = fmt.Errorf("json parse error: %v (raw: %s)", err, text)
				continue
			}

			log.Printf("[Groq-Sports] ✅ Success with model %s", model)
			return &result, nil
		}

		return nil, fmt.Errorf("429 all Groq models failed: %v", lastErr)
	})
}

func generateSportsWithMistral(content string) (*SportsPackage, error) {
	km := getMistralKM()
	if km.Count() == 0 {
		return nil, fmt.Errorf("no Mistral API keys configured")
	}

	prompt := getSportsPrompt(content)
	mistralModels := []string{"mistral-small-latest", "mistral-medium-latest", "mistral-large-latest"}

	return keymanager.ExecuteWithRotation(km, func(apiKey string) (*SportsPackage, error) {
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

			client := &http.Client{Timeout: 45 * time.Second}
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

			text := stripCodeFences(mistralResp.Choices[0].Message.Content)
			var result SportsPackage
			if err := json.Unmarshal([]byte(text), &result); err != nil {
				lastErr = fmt.Errorf("json parse error: %v (raw: %s)", err, text)
				continue
			}

			log.Printf("[Mistral-Sports] ✅ Success with model %s", model)
			return &result, nil
		}

		return nil, fmt.Errorf("429 all Mistral models failed: %v", lastErr)
	})
}

func generateSportsWithOpenAI(content string) (*SportsPackage, error) {
	km := getOpenAIKM()
	if km.Count() == 0 {
		return nil, fmt.Errorf("no OpenAI API keys configured")
	}

	prompt := getSportsPrompt(content)
	openaiModels := []string{"gpt-4o-mini", "gpt-3.5-turbo"}

	return keymanager.ExecuteWithRotation(km, func(apiKey string) (*SportsPackage, error) {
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

			if oaiResp.Error != nil {
				lastErr = fmt.Errorf("openai error: %s", oaiResp.Error.Message)
				continue
			}

			if len(oaiResp.Choices) == 0 {
				lastErr = fmt.Errorf("no choices")
				continue
			}

			text := stripCodeFences(oaiResp.Choices[0].Message.Content)
			var result SportsPackage
			if err := json.Unmarshal([]byte(text), &result); err != nil {
				lastErr = fmt.Errorf("json parse error: %v (raw: %s)", err, text)
				continue
			}

			log.Printf("[OpenAI-Sports] ✅ Success with model %s", model)
			return &result, nil
		}

		return nil, fmt.Errorf("429 all OpenAI models failed: %v", lastErr)
	})
}

func generateSportsWithGemini(content string) (*SportsPackage, error) {
	km := getGeminiKM()
	if km.Count() == 0 {
		return nil, fmt.Errorf("no Gemini API keys configured")
	}

	prompt := getSportsPrompt(content)
	models := []string{"gemini-2.5-flash", "gemini-2.5-flash-lite", "gemini-3.5-flash", "gemini-2.0-flash", "gemini-2.0-flash-lite", "gemini-1.5-flash"}

	return keymanager.ExecuteWithRotation(km, func(apiKey string) (*SportsPackage, error) {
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
					log.Printf("[Gemini-Sports] Model %s rate limited, trying next...", modelName)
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

			text := stripCodeFences(textOutput)
			var result SportsPackage
			if err := json.Unmarshal([]byte(text), &result); err != nil {
				lastErr = fmt.Errorf("json parse error: %v (raw: %s)", err, text)
				continue
			}

			log.Printf("[Gemini-Sports] ✅ Success with model %s", modelName)
			return &result, nil
		}

		return nil, fmt.Errorf("429 all Gemini models failed: %v", lastErr)
	})
}

func GenerateSportsPackage(content string) (*SportsPackage, error) {
	providers := getProviderOrder()

	type sportsGen func(string) (*SportsPackage, error)
	generators := map[string]sportsGen{
		"groq":    generateSportsWithGroq,
		"mistral": generateSportsWithMistral,
		"openai":  generateSportsWithOpenAI,
		"gemini":  generateSportsWithGemini,
	}

	var lastErr error
	for _, provider := range providers {
		gen, exists := generators[provider]
		if !exists {
			continue
		}

		log.Printf("[AI-Sports] Trying %s for sports package generation...", provider)
		result, err := gen(content)
		if err != nil {
			log.Printf("[AI-Sports] %s failed: %v", provider, err)
			lastErr = err
			continue
		}
		log.Printf("[AI-Sports] ✅ Sports package generated by %s", provider)
		return result, nil
	}

	return nil, fmt.Errorf("all AI providers failed for sports package: %v", lastErr)
}
