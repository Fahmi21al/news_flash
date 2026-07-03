package ffmpeg

import (
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// ─── FFmpeg/FFprobe Path Resolution ───
// Checks ./tools/ directory first (portable bundle), then falls back to system PATH

func getFFmpegPath() string {
	for _, p := range []string{
		filepath.Join(".", "tools", "ffmpeg.exe"),
		filepath.Join(".", "tools", "ffmpeg"),
	} {
		if _, err := os.Stat(p); err == nil {
			abs, _ := filepath.Abs(p)
			return abs
		}
	}
	return "ffmpeg" // system PATH
}

func getFFprobePath() string {
	for _, p := range []string{
		filepath.Join(".", "tools", "ffprobe.exe"),
		filepath.Join(".", "tools", "ffprobe"),
	} {
		if _, err := os.Stat(p); err == nil {
			abs, _ := filepath.Abs(p)
			return abs
		}
	}
	return "ffprobe" // system PATH
}

// ─── Constant render params (all slides MUST use the same values) ───
const (
	renderFPS        = 30
	renderWidth      = 1080
	renderHeight     = 1920
	renderCRF        = "18"
	renderPreset     = "medium"
	audioSampleRate  = "44100"
	audioChannels    = "1" // mono
	audioBitrate     = "128k"
)

type SlideData struct {
	ImageURL    string  `json:"image_url"`
	VideoURL    string  `json:"video_url"`
	Text        string  `json:"text"`
	Duration    float64 `json:"duration"`
	AudioBase64 string  `json:"audio_base64"` // per-slide audio (base64 WAV)
}

type ExportRequest struct {
	Slides     []SlideData `json:"slides"`
	TitleText  string      `json:"title_text"`
	SourceName string      `json:"source_name"`
}

func sanitizeFilename(title string) string {
	re := regexp.MustCompile(`[^a-zA-Z0-9\s\-_]`)
	safe := re.ReplaceAllString(title, "")
	safe = strings.TrimSpace(safe)
	safe = strings.ReplaceAll(safe, " ", "_")
	if len(safe) > 60 {
		safe = safe[:60]
	}
	if safe == "" {
		safe = "flash_news"
	}
	return safe
}

// escapeDrawtext escapes text for FFmpeg drawtext filter
func escapeDrawtext(text string) string {
	text = strings.ReplaceAll(text, `\`, `\\`)
	text = strings.ReplaceAll(text, "'", "'\\''")
	text = strings.ReplaceAll(text, ":", `\:`)
	text = strings.ReplaceAll(text, ";", `\;`)
	text = strings.ReplaceAll(text, "[", `\[`)
	text = strings.ReplaceAll(text, "]", `\]`)
	text = strings.ReplaceAll(text, "%", "%%")
	return text
}

func wrapText(text string, maxChars int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{text}
	}

	var lines []string
	var currentLine string

	for _, word := range words {
		testLine := currentLine
		if testLine != "" {
			testLine += " "
		}
		testLine += word

		if utf8.RuneCountInString(testLine) > maxChars && currentLine != "" {
			lines = append(lines, currentLine)
			currentLine = word
		} else {
			currentLine = testLine
		}
	}
	if currentLine != "" {
		lines = append(lines, currentLine)
	}
	return lines
}

// getRenderedDir returns a persistent directory to store rendered slides.
// All slides for a session go into the same parent dir so they're easy to find.
func getRenderedDir() string {
	dir := filepath.Join(os.TempDir(), "flashnews_rendered")
	os.MkdirAll(dir, 0755)
	return dir
}

// renderSlideWithAudio renders one slide with its own audio track.
// CRITICAL: All output files MUST have identical stream parameters:
//   - Video: libx264, yuv420p, 1080x1920, 30fps
//   - Audio: AAC, 44100Hz, mono, 128kbps
//
// This ensures concat with -c copy works perfectly.
//
// Steps:
//  1. Decode per-slide audio, probe its duration
//  2. Scale/crop source media to 1080x1920 at 30fps
//  3. Overlay PNG (if exists)
//  4. Burn text (source label + subtitle)
//  5. Merge video + audio into final MP4 (ALWAYS includes audio, silent if no TTS)
func renderSlideWithAudio(tempDir string, index int, slide SlideData, overlayPath string, fontPath string, sourceName string) (string, error) {

	// --- Step 1: Decode and save per-slide audio ---
	var slideAudioPath string
	var slideDuration float64

	if slide.AudioBase64 != "" {
		// Strip data URL prefix if present
		audioB64 := slide.AudioBase64
		if idx := strings.Index(audioB64, ","); idx != -1 {
			audioB64 = audioB64[idx+1:]
		}

		audioBytes, err := base64.StdEncoding.DecodeString(audioB64)
		if err != nil {
			return "", fmt.Errorf("failed to decode slide %d audio: %v", index+1, err)
		}
		slideAudioPath = filepath.Join(tempDir, fmt.Sprintf("slide_%d_audio.wav", index))
		if err := os.WriteFile(slideAudioPath, audioBytes, 0644); err != nil {
			return "", fmt.Errorf("failed to save slide %d audio: %v", index+1, err)
		}

		// Probe audio duration
		slideDuration = probeAudioDuration(slideAudioPath)
		log.Printf("[FFmpeg] Slide %d audio duration: %.2fs", index+1, slideDuration)
	}

	// Fallback duration
	if slideDuration <= 0 {
		if slide.Duration > 0 {
			slideDuration = slide.Duration
		} else {
			slideDuration = 5.0
		}
	}

	durationStr := fmt.Sprintf("%.3f", slideDuration)

	// --- Step 1b: Normalize audio to AAC with consistent params ---
	// If audio exists: convert WAV → AAC with forced sample rate/channels
	// If no audio: generate silent AAC track with matching params
	normalizedAudioPath := filepath.Join(tempDir, fmt.Sprintf("audio_norm_%d.m4a", index))

	if slideAudioPath != "" {
		// Convert TTS WAV to AAC with consistent params
		audioCmd := exec.Command(getFFmpegPath(), "-y",
			"-i", slideAudioPath,
			"-t", durationStr,
			"-c:a", "aac", "-b:a", audioBitrate,
			"-ar", audioSampleRate, "-ac", audioChannels,
			normalizedAudioPath,
		)
		out, err := audioCmd.CombinedOutput()
		if err != nil {
			log.Printf("[FFmpeg] Audio normalize failed for slide %d, will use silent: %v\n%s", index+1, err, string(out))
			slideAudioPath = "" // fall through to silent generation below
		} else {
			log.Printf("[FFmpeg] Slide %d audio normalized to AAC 44100Hz mono", index+1)
		}
	}

	if slideAudioPath == "" {
		// Generate silent audio track with identical params
		silentCmd := exec.Command(getFFmpegPath(), "-y",
			"-f", "lavfi", "-i", fmt.Sprintf("anullsrc=r=%s:cl=mono", audioSampleRate),
			"-t", durationStr,
			"-c:a", "aac", "-b:a", audioBitrate,
			normalizedAudioPath,
		)
		out, err := silentCmd.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("failed to generate silent audio for slide %d: %v\n%s", index+1, err, string(out))
		}
		log.Printf("[FFmpeg] Slide %d: generated silent audio (%.2fs)", index+1, slideDuration)
	}

	// --- Step 2: Get base video at 1080x1920 @ 30fps ---
	basePath := filepath.Join(tempDir, fmt.Sprintf("base_%d.mp4", index))
	vfScale := fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d",
		renderWidth, renderHeight, renderWidth, renderHeight)

	if slide.VideoURL != "" {
		bgPath := filepath.Join(tempDir, fmt.Sprintf("bg_%d.mp4", index))

		// Handle three cases: base64 data URL, local file path, remote HTTP URL
		if strings.HasPrefix(slide.VideoURL, "data:") {
			// Decode base64 video data URL
			parts := strings.SplitN(slide.VideoURL, ",", 2)
			if len(parts) != 2 {
				return "", fmt.Errorf("invalid video data URL for slide %d", index+1)
			}
			vidBytes, decErr := base64.StdEncoding.DecodeString(parts[1])
			if decErr != nil {
				return "", fmt.Errorf("failed to decode base64 video for slide %d: %v", index+1, decErr)
			}
			if writeErr := os.WriteFile(bgPath, vidBytes, 0644); writeErr != nil {
				return "", fmt.Errorf("failed to write video for slide %d: %v", index+1, writeErr)
			}
			log.Printf("[FFmpeg] Slide %d: video loaded from base64 data URL", index+1)
		} else if !strings.HasPrefix(slide.VideoURL, "http://") && !strings.HasPrefix(slide.VideoURL, "https://") {
			// Local file path — copy directly
			data, readErr := os.ReadFile(slide.VideoURL)
			if readErr != nil {
				return "", fmt.Errorf("failed to read local video for slide %d: %v", index+1, readErr)
			}
			if writeErr := os.WriteFile(bgPath, data, 0644); writeErr != nil {
				return "", fmt.Errorf("failed to copy local video for slide %d: %v", index+1, writeErr)
			}
			log.Printf("[FFmpeg] Slide %d: video loaded from local file", index+1)
		} else {
			// Remote HTTP URL
			if err := downloadFile(slide.VideoURL, bgPath); err != nil {
				return "", fmt.Errorf("download failed: %v", err)
			}
		}

		cmd := exec.Command(getFFmpegPath(), "-y",
			"-i", bgPath,
			"-t", durationStr,
			"-vf", vfScale,
			"-r", fmt.Sprintf("%d", renderFPS),
			"-c:v", "libx264", "-preset", renderPreset, "-crf", renderCRF,
			"-pix_fmt", "yuv420p", "-an",
			basePath,
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("scale failed: %v\n%s", err, string(out))
		}
	} else if slide.ImageURL != "" {
		imgPath := filepath.Join(tempDir, fmt.Sprintf("img_%d.jpg", index))
		if strings.HasPrefix(slide.ImageURL, "data:") {
			// Decode base64 data URL
			parts := strings.SplitN(slide.ImageURL, ",", 2)
			if len(parts) != 2 {
				return "", fmt.Errorf("invalid data URL for slide %d", index+1)
			}
			imgBytes, decErr := base64.StdEncoding.DecodeString(parts[1])
			if decErr != nil {
				return "", fmt.Errorf("failed to decode base64 image for slide %d: %v", index+1, decErr)
			}
			if writeErr := os.WriteFile(imgPath, imgBytes, 0644); writeErr != nil {
				return "", fmt.Errorf("failed to write image for slide %d: %v", index+1, writeErr)
			}
		} else if strings.HasPrefix(slide.ImageURL, "http://") || strings.HasPrefix(slide.ImageURL, "https://") {
			// Download from URL — return error if download fails
			if dlErr := downloadFile(slide.ImageURL, imgPath); dlErr != nil {
				return "", fmt.Errorf("failed to download image for slide %d from %q: %v", index+1, slide.ImageURL, dlErr)
			}
		} else {
			// Local file path — read and copy directly
			data, readErr := os.ReadFile(slide.ImageURL)
			if readErr != nil {
				return "", fmt.Errorf("failed to read local image for slide %d: %v", index+1, readErr)
			}
			if writeErr := os.WriteFile(imgPath, data, 0644); writeErr != nil {
				return "", fmt.Errorf("failed to copy local image for slide %d: %v", index+1, writeErr)
			}
			log.Printf("[FFmpeg] Slide %d: image loaded from local file", index+1)
		}
		// Verify the file was actually created and is not empty
		if fi, statErr := os.Stat(imgPath); statErr != nil || fi.Size() == 0 {
			return "", fmt.Errorf("image file missing or empty for slide %d (url: %q)", index+1, slide.ImageURL)
		}

		// Apply slow, smooth cinematic camera drift (floating camera effect) without high-frequency shake
		vfScaleMotion := fmt.Sprintf(
			"scale=1242:2208:force_original_aspect_ratio=increase,crop=%d:%d:"+
				"'((in_w-%d)/2)+(((in_w-%d)/2)-10)*sin(t*0.08)':"+
				"'((in_h-%d)/2)+(((in_h-%d)/2)-10)*cos(t*0.08)'",
			renderWidth, renderHeight, renderWidth, renderWidth, renderHeight, renderHeight,
		)

		// Loop image for the audio duration at forced 30fps with motion filter
		cmd := exec.Command(getFFmpegPath(), "-y",
			"-loop", "1", "-i", imgPath,
			"-t", durationStr,
			"-vf", vfScaleMotion,
			"-r", fmt.Sprintf("%d", renderFPS),
			"-c:v", "libx264", "-preset", renderPreset, "-crf", renderCRF,
			"-pix_fmt", "yuv420p", "-an",
			basePath,
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("image scale failed: %v\n%s", err, string(out))
		}
	} else {
		return "", fmt.Errorf("no source media for slide %d", index+1)
	}

	currentPath := basePath

	// --- Step 3: Overlay PNG ---
	if overlayPath != "" {
		overlaidPath := filepath.Join(tempDir, fmt.Sprintf("ovr_%d.mp4", index))
		cmd := exec.Command(getFFmpegPath(), "-y",
			"-i", currentPath,
			"-i", overlayPath,
			"-filter_complex", fmt.Sprintf("[1:v]scale=%d:%d[ovr];[0:v][ovr]overlay=0:0", renderWidth, renderHeight),
			"-r", fmt.Sprintf("%d", renderFPS),
			"-c:v", "libx264", "-preset", renderPreset, "-crf", renderCRF,
			"-pix_fmt", "yuv420p", "-an",
			overlaidPath,
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			log.Printf("[FFmpeg] Overlay pass failed (continuing without): %v\n%s", err, string(out))
		} else {
			currentPath = overlaidPath
		}
	}

	// --- Step 4: Burn text (source label + subtitle) ---
	textPath := filepath.Join(tempDir, fmt.Sprintf("txt_%d.mp4", index))

	var vfParts []string

	// Source label
	srcText := escapeDrawtext(sourceName)
	vfParts = append(vfParts, fmt.Sprintf(
		"drawtext=fontfile='%s':text='%s':fontcolor=0x333333:fontsize=28:x=200:y=1810",
		fontPath, srcText,
	))

	// Subtitle lines with fade-in animation
	lines := wrapText(slide.Text, 22)
	lineHeight := 55
	fontSize := 40
	totalHeight := len(lines) * lineHeight
	baseY := 1520 - totalHeight/2

	for i, line := range lines {
		safeLine := escapeDrawtext(line)
		y := baseY + (i * lineHeight)

		delay := float64(i) * 0.12
		end := delay + 0.5
		alphaExpr := fmt.Sprintf("if(lt(t\\,%0.2f)\\,0\\,if(lt(t\\,%0.2f)\\,(t-%0.2f)/0.5\\,1))", delay, end, delay)

		vfParts = append(vfParts, fmt.Sprintf(
			"drawtext=fontfile='%s':text='%s':fontcolor=black:fontsize=%d:x=(w-text_w)/2:y=%d:alpha='%s'",
			fontPath, safeLine, fontSize, y, alphaExpr,
		))
	}

	vfFilter := strings.Join(vfParts, ",")

	cmd := exec.Command(getFFmpegPath(), "-y",
		"-i", currentPath,
		"-vf", vfFilter,
		"-r", fmt.Sprintf("%d", renderFPS),
		"-c:v", "libx264", "-preset", renderPreset, "-crf", renderCRF,
		"-pix_fmt", "yuv420p", "-an",
		textPath,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		// Fallback: simple text without animation
		log.Printf("[FFmpeg] Text pass failed, trying simple mode: %v\n%s", err, string(out))

		var simpleParts []string
		simpleParts = append(simpleParts, fmt.Sprintf(
			"drawtext=fontfile='%s':text='%s':fontcolor=0x333333:fontsize=28:x=200:y=1810",
			fontPath, srcText,
		))
		fullText := escapeDrawtext(slide.Text)
		simpleParts = append(simpleParts, fmt.Sprintf(
			"drawtext=fontfile='%s':text='%s':fontcolor=black:fontsize=%d:x=(w-text_w)/2:y=1500",
			fontPath, fullText, fontSize,
		))
		simpleVf := strings.Join(simpleParts, ",")

		cmd2 := exec.Command(getFFmpegPath(), "-y",
			"-i", currentPath,
			"-vf", simpleVf,
			"-r", fmt.Sprintf("%d", renderFPS),
			"-c:v", "libx264", "-preset", renderPreset, "-crf", renderCRF,
			"-pix_fmt", "yuv420p", "-an",
			textPath,
		)
		out2, err2 := cmd2.CombinedOutput()
		if err2 != nil {
			return "", fmt.Errorf("text burn failed: %v\n%s", err2, string(out2))
		}
	}

	currentPath = textPath

	// --- Step 5: Merge video + normalized audio → final segment ---
	// ALWAYS merge with audio (normalized AAC or silent AAC)
	// This guarantees ALL segments have identical stream structure: [video:h264 + audio:aac]
	finalPath := filepath.Join(tempDir, fmt.Sprintf("seg_%d.mp4", index))

	mergeCmd := exec.Command(getFFmpegPath(), "-y",
		"-i", currentPath,
		"-i", normalizedAudioPath,
		"-t", durationStr,
		"-c:v", "copy",
		"-c:a", "copy", // audio is already AAC 44100Hz mono from step 1b
		"-map", "0:v:0", "-map", "1:a:0",
		"-movflags", "+faststart",
		finalPath,
	)
	out, err = mergeCmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("video+audio merge failed for slide %d: %v\n%s", index+1, err, string(out))
	}

	log.Printf("[FFmpeg] ✅ Slide %d final: %s (%.2fs, 30fps, AAC 44100Hz mono)", index+1, finalPath, slideDuration)
	return finalPath, nil
}

// ─── Single Slide Rendering (for per-slide preview) ───

type SingleSlideRequest struct {
	Slide      SlideData `json:"slide"`
	SlideIndex int       `json:"slide_index"`
	SourceName string    `json:"source_name"`
}

type SingleSlideResult struct {
	OutputPath string  `json:"output_path"`
	Duration   float64 `json:"duration"`
}

func findOverlay() string {
	exePath, _ := os.Executable()
	for _, cp := range []string{
		filepath.Join(filepath.Dir(exePath), "assets", "overlay.png"),
		filepath.Join("assets", "overlay.png"),
		filepath.Join("backend", "assets", "overlay.png"),
	} {
		if _, err := os.Stat(cp); err == nil {
			abs, _ := filepath.Abs(cp)
			return abs
		}
	}
	return ""
}

// RenderSingleSlide renders one slide independently and returns the path + duration.
// Rendered files go to a persistent directory so they survive between API calls.
func RenderSingleSlide(req SingleSlideRequest) (*SingleSlideResult, error) {
	// Use a persistent rendered directory — each slide gets its own sub-folder
	renderDir := getRenderedDir()
	slideDir := filepath.Join(renderDir, fmt.Sprintf("slide_%d_%s", req.SlideIndex, uuid.New().String()))
	if err := os.MkdirAll(slideDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create slide dir: %v", err)
	}

	fontPath := `C\:/Windows/Fonts/arial.ttf`
	overlayPath := findOverlay()
	if overlayPath != "" {
		log.Printf("[FFmpeg] ✅ Overlay: %s", overlayPath)
	}

	sourceName := req.SourceName
	if sourceName == "" {
		sourceName = "News"
	}

	log.Printf("[FFmpeg] Rendering single slide %d...", req.SlideIndex+1)
	segPath, err := renderSlideWithAudio(slideDir, req.SlideIndex, req.Slide, overlayPath, fontPath, sourceName)
	if err != nil {
		return nil, fmt.Errorf("slide %d render failed: %v", req.SlideIndex+1, err)
	}
	log.Printf("[FFmpeg] ✅ Single slide %d done: %s", req.SlideIndex+1, segPath)

	// Probe output duration
	dur := probeVideoDuration(segPath)

	return &SingleSlideResult{
		OutputPath: segPath,
		Duration:   dur,
	}, nil
}

// probeVideoDuration returns the duration of a video file in seconds
func probeVideoDuration(videoPath string) float64 {
	cmd := exec.Command(getFFprobePath(),
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		videoPath,
	)
	out, err := cmd.Output()
	if err != nil {
		log.Printf("[FFmpeg] ffprobe video failed: %v", err)
		return 0
	}
	var dur float64
	fmt.Sscanf(strings.TrimSpace(string(out)), "%f", &dur)
	return dur
}

// ─── Concat Pre-Rendered Slides ───

type ConcatRequest struct {
	SlidePaths      []string `json:"slide_paths"`
	TitleText       string   `json:"title_text"`
	BacksoundURL    string   `json:"backsound_url"`    // optional: audio URL to mix as background
	BacksoundVolume float64  `json:"backsound_volume"` // 0.0-1.0, default 0.33 (33%)
}

// ConcatSlides joins pre-rendered slides into one video using stream copy.
// Since all slides were rendered with identical params (30fps, h264, yuv420p, aac 44100Hz mono),
// -c copy simply joins them without any re-encoding or processing.
// If BacksoundURL is set, the backsound is downloaded and mixed at BacksoundVolume (default 33%).
func ConcatSlides(req ConcatRequest) (string, error) {
	if len(req.SlidePaths) == 0 {
		return "", fmt.Errorf("no slide paths provided")
	}

	// Verify all slide files exist before starting
	for i, sp := range req.SlidePaths {
		if _, err := os.Stat(sp); os.IsNotExist(err) {
			return "", fmt.Errorf("slide %d file not found: %s", i+1, sp)
		}
	}

	tempDir := filepath.Join(os.TempDir(), "flashnews_concat_"+uuid.New().String())
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create temp dir: %v", err)
	}

	// Write concat file with forward slashes for FFmpeg compatibility
	concatFile := filepath.Join(tempDir, "concat.txt")
	var buf strings.Builder
	for _, sp := range req.SlidePaths {
		buf.WriteString(fmt.Sprintf("file '%s'\n", strings.ReplaceAll(sp, `\`, `/`)))
	}
	if err := os.WriteFile(concatFile, []byte(buf.String()), 0644); err != nil {
		return "", fmt.Errorf("failed to write concat file: %v", err)
	}

	log.Printf("[FFmpeg] Concat file contents:\n%s", buf.String())

	safeTitle := sanitizeFilename(req.TitleText)
	concatOutputPath := filepath.Join(tempDir, safeTitle+"_raw.mp4")

	// Stream copy — all slides have identical stream params (h264 30fps + aac 44100Hz mono)
	log.Printf("[FFmpeg] Concatenating %d slides with stream copy (-c copy)...", len(req.SlidePaths))
	concatCmd := exec.Command(getFFmpegPath(), "-y",
		"-f", "concat", "-safe", "0", "-i", concatFile,
		"-c", "copy",
		"-movflags", "+faststart",
		concatOutputPath,
	)
	out, err := concatCmd.CombinedOutput()
	if err != nil {
		log.Printf("[FFmpeg] ❌ Concat output:\n%s", string(out))
		return "", fmt.Errorf("concat failed: %v\n%s", err, string(out))
	}

	// ── Backsound mixing ──
	outputPath := filepath.Join(tempDir, safeTitle+".mp4")

	if req.BacksoundURL != "" {
		log.Printf("[FFmpeg] Mixing backsound from: %s", req.BacksoundURL)

		// Fetch backsound: copy directly if local file, otherwise download via HTTP
		backsoundPath := filepath.Join(tempDir, "backsound_raw")
		isLocalFile := !strings.HasPrefix(req.BacksoundURL, "http://") && !strings.HasPrefix(req.BacksoundURL, "https://")
		if isLocalFile {
			resolvedPath := req.BacksoundURL
			normalizedURL := strings.ReplaceAll(req.BacksoundURL, `\`, `/`)
			cleanPath := normalizedURL
			if strings.HasPrefix(normalizedURL, "backend/") {
				cleanPath = strings.TrimPrefix(normalizedURL, "backend/")
			}

			candidates := []string{
				req.BacksoundURL,
				cleanPath,
				filepath.Join("assets", cleanPath),
				filepath.Join("backend", "assets", cleanPath),
				filepath.Join("backend", cleanPath),
				filepath.Join("assets", req.BacksoundURL),
				filepath.Join("backend", "assets", req.BacksoundURL),
				filepath.Join("backend", req.BacksoundURL),
			}

			found := false
			for _, cand := range candidates {
				if _, err := os.Stat(cand); err == nil {
					resolvedPath = cand
					found = true
					break
				}
			}

			if !found {
				for _, fallback := range []string{
					filepath.Join("assets", "backsound.mp3"),
					filepath.Join("backend", "assets", "backsound.mp3"),
				} {
					if _, err := os.Stat(fallback); err == nil {
						resolvedPath = fallback
						break
					}
				}
			}
			log.Printf("[FFmpeg] Resolving local backsound path to: %s", resolvedPath)
			data, readErr := os.ReadFile(resolvedPath)
			if readErr != nil {
				log.Printf("[FFmpeg] ⚠️ Backsound local read failed, skipping: %v", readErr)
				return concatOutputPath, nil
			}
			if writeErr := os.WriteFile(backsoundPath, data, 0644); writeErr != nil {
				log.Printf("[FFmpeg] ⚠️ Backsound local copy failed, skipping: %v", writeErr)
				return concatOutputPath, nil
			}
			log.Printf("[FFmpeg] ✅ Backsound loaded from local file")
		} else if err := downloadFile(req.BacksoundURL, backsoundPath); err != nil {
			log.Printf("[FFmpeg] ⚠️ Backsound download failed, skipping: %v", err)
			return concatOutputPath, nil
		}

		// Probe total video duration to know how long to loop backsound
		totalDur := probeVideoDuration(concatOutputPath)
		if totalDur <= 0 {
			totalDur = 30.0 // safe default
		}
		durStr := fmt.Sprintf("%.3f", totalDur)

		// Normalize volume
		vol := req.BacksoundVolume
		if vol <= 0 || vol > 1.5 {
			vol = 0.33
		}
		volStr := fmt.Sprintf("%.2f", vol)

		log.Printf("[FFmpeg] Backsound: %.2fs total, volume %.0f%%", totalDur, vol*100)

		// Mix: loop backsound to video duration, blend with TTS at configured volume
		// amix: input 0 = video audio (TTS at 100%), input 1 = backsound at vol%
		amixFilter := fmt.Sprintf(
			"[0:a]volume=1.0[tts];[1:a]volume=%s,aloop=loop=-1:size=2e+09[bg];[tts][bg]amix=inputs=2:duration=first:dropout_transition=3[aout]",
			volStr,
		)

		mixCmd := exec.Command(getFFmpegPath(), "-y",
			"-i", concatOutputPath,
			"-i", backsoundPath,
			"-t", durStr,
			"-filter_complex", amixFilter,
			"-map", "0:v:0",
			"-map", "[aout]",
			"-c:v", "copy",
			"-c:a", "aac", "-b:a", audioBitrate, "-ar", audioSampleRate, "-ac", "1",
			"-movflags", "+faststart",
			outputPath,
		)
		mixOut, mixErr := mixCmd.CombinedOutput()
		if mixErr != nil {
			log.Printf("[FFmpeg] ⚠️ Backsound mix failed, using video without backsound: %v\n%s", mixErr, string(mixOut))
			// Fallback: rename the raw concat
			os.Rename(concatOutputPath, outputPath)
		} else {
			log.Printf("[FFmpeg] ✅ Backsound mixed at %.0f%% volume", vol*100)
		}
	} else {
		// No backsound — just rename concat output
		if err := os.Rename(concatOutputPath, outputPath); err != nil {
			outputPath = concatOutputPath
		}
	}

	// Verify output
	outDur := probeVideoDuration(outputPath)
	log.Printf("[FFmpeg] ✅ Concat done: %s (%.2fs total)", outputPath, outDur)

	return outputPath, nil
}

// ─── Full Render (legacy/batch) ───

func RenderVideo(req ExportRequest) (string, error) {
	tempDir := filepath.Join(os.TempDir(), "flashnews_export_"+uuid.New().String())
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create temp dir: %v", err)
	}

	if len(req.Slides) == 0 {
		return "", fmt.Errorf("no slides provided")
	}

	fontPath := `C\:/Windows/Fonts/arial.ttf`
	overlayPath := findOverlay()
	if overlayPath != "" {
		log.Printf("[FFmpeg] ✅ Overlay: %s", overlayPath)
	}

	sourceName := req.SourceName
	if sourceName == "" {
		sourceName = "News"
	}

	var segmentPaths []string
	for i, slide := range req.Slides {
		log.Printf("[FFmpeg] Rendering slide %d/%d...", i+1, len(req.Slides))
		segPath, err := renderSlideWithAudio(tempDir, i, slide, overlayPath, fontPath, sourceName)
		if err != nil {
			log.Printf("[FFmpeg] ❌ Slide %d failed: %v", i+1, err)
			continue
		}
		log.Printf("[FFmpeg] ✅ Slide %d done", i+1)
		segmentPaths = append(segmentPaths, segPath)
	}

	if len(segmentPaths) == 0 {
		return "", fmt.Errorf("no slides could be rendered")
	}

	concatFile := filepath.Join(tempDir, "concat.txt")
	var buf strings.Builder
	for _, sp := range segmentPaths {
		buf.WriteString(fmt.Sprintf("file '%s'\n", strings.ReplaceAll(sp, `\`, `/`)))
	}
	os.WriteFile(concatFile, []byte(buf.String()), 0644)

	safeTitle := sanitizeFilename(req.TitleText)
	outputPath := filepath.Join(tempDir, safeTitle+".mp4")

	// Stream copy — all segments have identical codecs from renderSlideWithAudio
	concatCmd := exec.Command(getFFmpegPath(), "-y",
		"-f", "concat", "-safe", "0", "-i", concatFile,
		"-c", "copy",
		"-movflags", "+faststart",
		outputPath,
	)
	out, err := concatCmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("concat failed: %v\n%s", err, string(out))
	}

	return outputPath, nil
}

func probeAudioDuration(audioPath string) float64 {
	cmd := exec.Command(getFFprobePath(),
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		audioPath,
	)
	out, err := cmd.Output()
	if err != nil {
		log.Printf("[FFmpeg] ffprobe failed: %v", err)
		return 0
	}

	var dur float64
	fmt.Sscanf(strings.TrimSpace(string(out)), "%f", &dur)
	return dur
}

func downloadFile(url string, destPath string) error {
	client := &http.Client{
		Timeout: 60 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}
	// Mimic a browser to avoid 403s from CDN servers
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36")
	req.Header.Set("Accept", "image/webp,image/apng,image/*,*/*;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("http request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("server returned HTTP %d for %s", resp.StatusCode, url)
	}

	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create dest file: %v", err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to write downloaded data: %v", err)
	}
	return nil
}

// ─── Cleanup ───

type CleanupResult struct {
	DeletedDirs  int     `json:"deleted_dirs"`
	FreedSpaceMB float64 `json:"freed_space_mb"`
}

// CleanupRenderedFiles removes all flashnews temp directories (rendered slides, concat outputs, exports).
func CleanupRenderedFiles() (*CleanupResult, error) {
	tempDir := os.TempDir()
	entries, err := os.ReadDir(tempDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read temp dir: %v", err)
	}

	result := &CleanupResult{}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "flashnews_") {
			continue
		}

		dirPath := filepath.Join(tempDir, name)

		// Calculate size before deleting
		var dirSize int64
		filepath.Walk(dirPath, func(_ string, info os.FileInfo, _ error) error {
			if info != nil && !info.IsDir() {
				dirSize += info.Size()
			}
			return nil
		})

		if err := os.RemoveAll(dirPath); err != nil {
			log.Printf("[Cleanup] Failed to remove %s: %v", name, err)
			continue
		}

		result.DeletedDirs++
		result.FreedSpaceMB += float64(dirSize) / (1024 * 1024)
		log.Printf("[Cleanup] Removed %s (%.2f MB)", name, float64(dirSize)/(1024*1024))
	}

	log.Printf("[Cleanup] ✅ Done: %d dirs removed, %.2f MB freed", result.DeletedDirs, result.FreedSpaceMB)
	return result, nil
}
