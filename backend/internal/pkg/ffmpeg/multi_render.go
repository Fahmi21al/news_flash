package ffmpeg

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// ─── Types for Multi-News Flash Feature ───

// MultiArticleRenderRequest holds data for rendering one article clip (1 slide).
type MultiArticleRenderRequest struct {
	ArticleIndex    int    `json:"article_index"`
	ArticleImageURL string `json:"article_image_url"`
	FlashText       string `json:"flash_text"`
	AudioBase64     string `json:"audio_base64"`
	SourceName      string `json:"source_name"`
}

// MultiArticleRenderResult is returned after rendering one article clip.
type MultiArticleRenderResult struct {
	OutputPath string  `json:"output_path"`
	Duration   float64 `json:"duration"`
}

// MultiConcatRequest is used to concat multiple article clips with xfade transitions.
type MultiConcatRequest struct {
	ArticlePaths       []string `json:"article_paths"`
	TitleText          string   `json:"title_text"`
	Transition         string   `json:"transition"`
	TransitionDuration float64  `json:"transition_duration"`
}

// ─── Directory helpers ───

func getMultiRenderedDir() string {
	dir := filepath.Join(os.TempDir(), "flashnews_multi_rendered")
	os.MkdirAll(dir, 0755)
	return dir
}

// ─── Render one article into a single-slide video clip ───

// RenderArticleClip renders a single article as a 1-slide video clip.
// Uses the article's image as background (no Pexels / video background).
// Internally reuses renderSlideWithAudio from export.go (same package).
func RenderArticleClip(req MultiArticleRenderRequest) (*MultiArticleRenderResult, error) {
	renderDir := getMultiRenderedDir()
	slideDir := filepath.Join(renderDir, fmt.Sprintf("article_%d_%s", req.ArticleIndex, uuid.New().String()))
	if err := os.MkdirAll(slideDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create clip dir: %v", err)
	}

	fontPath := `C\:/Windows/Fonts/arial.ttf`
	overlayPath := findOverlay()
	if overlayPath != "" {
		log.Printf("[Multi] Using overlay: %s", overlayPath)
	}

	sourceName := req.SourceName
	if sourceName == "" {
		sourceName = "Flash News"
	}

	// Build SlideData — 1 slide, image-only background.
	slide := SlideData{
		ImageURL:    req.ArticleImageURL,
		Text:        req.FlashText,
		Duration:    0,              // determined from TTS audio duration
		AudioBase64: req.AudioBase64,
	}

	log.Printf("[Multi] Rendering article clip %d...", req.ArticleIndex+1)
	segPath, err := renderSlideWithAudio(slideDir, 0, slide, overlayPath, fontPath, sourceName)
	if err != nil {
		return nil, fmt.Errorf("article clip %d render failed: %v", req.ArticleIndex+1, err)
	}

	dur := probeVideoDuration(segPath)
	log.Printf("[Multi] ✅ Article clip %d done: %s (%.2fs)", req.ArticleIndex+1, segPath, dur)

	return &MultiArticleRenderResult{
		OutputPath: segPath,
		Duration:   dur,
	}, nil
}

// ─── Concat article clips with xfade transitions ───

// ConcatArticleVideos joins multiple per-article video clips into a single video.
// Applies xfade (video) + acrossfade (audio) transitions between each clip.
// Falls back to stream-copy concat if xfade fails.
func ConcatArticleVideos(req MultiConcatRequest) (string, error) {
	n := len(req.ArticlePaths)
	if n == 0 {
		return "", fmt.Errorf("no article paths provided")
	}

	// Validate all clip files exist.
	for i, p := range req.ArticlePaths {
		if _, err := os.Stat(p); os.IsNotExist(err) {
			return "", fmt.Errorf("article clip %d not found: %s", i+1, p)
		}
	}

	tempDir := filepath.Join(os.TempDir(), "flashnews_multi_concat_"+uuid.New().String())
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create concat dir: %v", err)
	}

	safeTitle := sanitizeFilename(req.TitleText)
	if safeTitle == "" {
		safeTitle = "multi_flash_news"
	}
	outputPath := filepath.Join(tempDir, safeTitle+".mp4")

	// Single clip — just copy.
	if n == 1 {
		log.Printf("[Multi] Single clip, copying without transition...")
		cmd := exec.Command(getFFmpegPath(), "-y",
			"-i", req.ArticlePaths[0],
			"-c", "copy",
			"-movflags", "+faststart",
			outputPath,
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("single clip copy failed: %v\n%s", err, out)
		}
		return outputPath, nil
	}

	// Validate / normalise transition settings.
	transition := req.Transition
	validTransitions := map[string]bool{
		"fade": true, "dissolve": true, "wipeleft": true, "wiperight": true,
		"slideleft": true, "slideright": true, "pixelize": true,
		"smoothleft": true, "smoothright": true,
	}
	if !validTransitions[transition] {
		transition = "fade"
	}

	transT := req.TransitionDuration
	if transT <= 0 {
		transT = 0.5
	}
	if transT > 1.5 {
		transT = 1.5
	}

	// Probe clip durations.
	durations := make([]float64, n)
	minDur := 99999.0
	for i, p := range req.ArticlePaths {
		d := probeVideoDuration(p)
		if d <= 0 {
			d = 5.0
		}
		durations[i] = d
		if d < minDur {
			minDur = d
		}
		log.Printf("[Multi] Clip %d duration: %.2fs", i+1, d)
	}

	// Guard: transition must be shorter than the shortest clip.
	if transT >= minDur*0.8 {
		transT = minDur * 0.3
		log.Printf("[Multi] Adjusted transition to %.2fs (clip too short)", transT)
	}

	// Build ffmpeg args.
	args := []string{"-y"}
	for _, p := range req.ArticlePaths {
		args = append(args, "-i", p)
	}

	// Build filter_complex for video (xfade) and audio (acrossfade).
	//
	// For N clips with durations d[0..N-1] and transition T:
	//   xfade at segment i (connecting clip i and i+1):
	//     offset = sum(d[0..i-1]) + d[i] - (i+1)*T
	//   which equals: cumOffset += d[i-1] - T before each iteration
	var fc strings.Builder
	cumOffset := 0.0
	lastV := "[0:v]"
	lastA := "[0:a]"

	for i := 1; i < n; i++ {
		cumOffset += durations[i-1] - transT

		var nextV, nextA string
		if i == n-1 {
			nextV = "[vo]"
			nextA = "[ao]"
		} else {
			nextV = fmt.Sprintf("[v%d]", i)
			nextA = fmt.Sprintf("[a%d]", i)
		}

		fc.WriteString(fmt.Sprintf(
			"%s[%d:v]xfade=transition=%s:duration=%.3f:offset=%.3f%s;",
			lastV, i, transition, transT, cumOffset, nextV,
		))
		fc.WriteString(fmt.Sprintf(
			"%s[%d:a]acrossfade=d=%.3f%s;",
			lastA, i, transT, nextA,
		))

		lastV = nextV
		lastA = nextA
	}

	fcStr := strings.TrimSuffix(fc.String(), ";")

	args = append(args,
		"-filter_complex", fcStr,
		"-map", "[vo]", "-map", "[ao]",
		"-c:v", "libx264", "-preset", renderPreset, "-crf", renderCRF,
		"-c:a", "aac", "-b:a", audioBitrate,
		"-pix_fmt", "yuv420p",
		"-movflags", "+faststart",
		outputPath,
	)

	log.Printf("[Multi] xfade concat: %d clips, transition=%s (%.2fs)", n, transition, transT)
	log.Printf("[Multi] filter_complex: %s", fcStr)

	cmd := exec.Command(getFFmpegPath(), args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[Multi] ❌ xfade failed, falling back to simple concat:\n%s", string(out))
		return multiConcatFallback(req.ArticlePaths, outputPath)
	}

	dur := probeVideoDuration(outputPath)
	log.Printf("[Multi] ✅ xfade concat done: %s (%.2fs total)", outputPath, dur)
	return outputPath, nil
}

// multiConcatFallback uses stream-copy concat (hard cuts, no transitions).
// Used when xfade fails (e.g., clip duration too short, codec mismatch).
func multiConcatFallback(paths []string, outputPath string) (string, error) {
	tempDir := filepath.Dir(outputPath)
	concatFile := filepath.Join(tempDir, "concat_fallback.txt")

	var buf strings.Builder
	for _, p := range paths {
		buf.WriteString(fmt.Sprintf("file '%s'\n", strings.ReplaceAll(p, `\`, `/`)))
	}
	if err := os.WriteFile(concatFile, []byte(buf.String()), 0644); err != nil {
		return "", fmt.Errorf("failed to write concat list: %v", err)
	}

	log.Printf("[Multi] Fallback concat list:\n%s", buf.String())

	cmd := exec.Command(getFFmpegPath(), "-y",
		"-f", "concat", "-safe", "0", "-i", concatFile,
		"-c", "copy",
		"-movflags", "+faststart",
		outputPath,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("fallback concat failed: %v\n%s", err, out)
	}

	log.Printf("[Multi] ✅ Fallback concat done: %s", outputPath)
	return outputPath, nil
}
