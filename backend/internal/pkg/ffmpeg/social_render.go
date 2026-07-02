package ffmpeg

import (
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// ─── Types ───

// SocialSlideRequest is used to render one social media slide (slide 1 or slide 3).
type SocialSlideRequest struct {
	// Slide number: 1 or 3 (slide 2 is handled differently — full video, no TTS)
	SlideNum int `json:"slide_num"`

	// Local path to the downloaded social media video
	VideoPath string `json:"video_path"`

	// TTS audio (base64 encoded WAV/MP3) — required for slide 1 and 3
	AudioBase64 string `json:"audio_base64"`

	// Source label shown on the video (e.g. "TikTok", "Instagram")
	SourceName string `json:"source_name"`

	// TTS text to burn as subtitle on the video (slide 1 and 3)
	TtsText string `json:"tts_text"`
}

// SocialSlideResult is returned after rendering one social slide.
type SocialSlideResult struct {
	OutputPath string  `json:"output_path"`
	Duration   float64 `json:"duration"`
}

// SocialConcatRequest is used to concat 3 social media slides into one final video.
type SocialConcatRequest struct {
	// Path of the rendered slide 1 (from RenderSocialSlide)
	Slide1Path string `json:"slide1_path"`

	// Local path to the original downloaded video (used as slide 2 — full video)
	Slide2VideoPath string `json:"slide2_video_path"`

	// Path of the rendered slide 3 (from RenderSocialSlide)
	Slide3Path string `json:"slide3_path"`

	// Title for output filename
	TitleText string `json:"title_text"`

	// Backsound volume 0.0-1.0 (default 0.20)
	BacksoundVolume float64 `json:"backsound_volume"`
}

// ─── Overlay helpers ───

// findOverlay2 returns the path of overlay_2.png (for slide 2).
func findOverlay2() string {
	exePath, _ := os.Executable()
	for _, cp := range []string{
		filepath.Join(filepath.Dir(exePath), "assets", "overlay_2.png"),
		filepath.Join("assets", "overlay_2.png"),
		filepath.Join("backend", "assets", "overlay_2.png"),
	} {
		if _, err := os.Stat(cp); err == nil {
			abs, _ := filepath.Abs(cp)
			return abs
		}
	}
	return ""
}

// findLocalBacksound returns the path of the built-in backsound.mp3.
func findLocalBacksound() string {
	exePath, _ := os.Executable()
	for _, cp := range []string{
		filepath.Join(filepath.Dir(exePath), "assets", "backsound.mp3"),
		filepath.Join("assets", "backsound.mp3"),
		filepath.Join("backend", "assets", "backsound.mp3"),
	} {
		if _, err := os.Stat(cp); err == nil {
			abs, _ := filepath.Abs(cp)
			return abs
		}
	}
	return ""
}

// ─── Social Slide Render ───

// getSocialRenderedDir returns a persistent directory for social slide renders.
func getSocialRenderedDir() string {
	dir := filepath.Join(os.TempDir(), "flashnews_social_rendered")
	os.MkdirAll(dir, 0755)
	return dir
}

// RenderSocialSlide renders one social media slide (1 or 3) with TTS audio + overlay.
// Slide duration = TTS audio duration + 2 seconds.
// Uses the same 1080x1920 @ 30fps spec as all other slides.
func RenderSocialSlide(req SocialSlideRequest) (*SocialSlideResult, error) {
	renderDir := getSocialRenderedDir()
	slideDir := filepath.Join(renderDir, fmt.Sprintf("social_slide%d_%s", req.SlideNum, uuid.New().String()))
	if err := os.MkdirAll(slideDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create slide dir: %v", err)
	}

	fontPath := `C\:/Windows/Fonts/arial.ttf`

	// ── Step 1: Decode and save audio ──
	if req.AudioBase64 == "" {
		return nil, fmt.Errorf("SocialSlide %d: audio_base64 wajib diisi", req.SlideNum)
	}

	audioB64 := req.AudioBase64
	if idx := strings.Index(audioB64, ","); idx != -1 {
		audioB64 = audioB64[idx+1:]
	}
	audioBytes, err := base64.StdEncoding.DecodeString(audioB64)
	if err != nil {
		return nil, fmt.Errorf("SocialSlide %d: gagal decode audio base64: %v", req.SlideNum, err)
	}

	rawAudioPath := filepath.Join(slideDir, "tts_raw.wav")
	if err := os.WriteFile(rawAudioPath, audioBytes, 0644); err != nil {
		return nil, fmt.Errorf("SocialSlide %d: gagal simpan audio: %v", req.SlideNum, err)
	}

	ttsDuration := probeAudioDuration(rawAudioPath)
	if ttsDuration <= 0 {
		ttsDuration = 5.0
	}
	// Slide duration = TTS duration + 2 seconds
	slideDuration := ttsDuration + 2.0
	durationStr := fmt.Sprintf("%.3f", slideDuration)

	log.Printf("[Social] Slide %d: TTS=%.2fs → slide=%.2fs", req.SlideNum, ttsDuration, slideDuration)

	// ── Step 1b: Normalize audio to AAC ──
	normalizedAudioPath := filepath.Join(slideDir, "audio_norm.m4a")
	audioCmd := exec.Command(getFFmpegPath(), "-y",
		"-i", rawAudioPath,
		"-t", durationStr,
		"-c:a", "aac", "-b:a", audioBitrate,
		"-ar", audioSampleRate, "-ac", audioChannels,
		normalizedAudioPath,
	)
	if out, err := audioCmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("SocialSlide %d: normalize audio gagal: %v\n%s", req.SlideNum, err, string(out))
	}

	// ── Step 2: Scale/crop video to 1080x1920 @ 30fps ──
	if req.VideoPath == "" {
		return nil, fmt.Errorf("SocialSlide %d: video_path wajib diisi", req.SlideNum)
	}
	if _, err := os.Stat(req.VideoPath); err != nil {
		return nil, fmt.Errorf("SocialSlide %d: video tidak ditemukan di %s", req.SlideNum, req.VideoPath)
	}

	vfScale := fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d",
		renderWidth, renderHeight, renderWidth, renderHeight)

	basePath := filepath.Join(slideDir, "base.mp4")
	scaleCmd := exec.Command(getFFmpegPath(), "-y",
		"-i", req.VideoPath,
		"-t", durationStr,
		"-vf", vfScale,
		"-r", fmt.Sprintf("%d", renderFPS),
		"-c:v", "libx264", "-preset", renderPreset, "-crf", renderCRF,
		"-pix_fmt", "yuv420p", "-an",
		basePath,
	)
	if out, err := scaleCmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("SocialSlide %d: scale video gagal: %v\n%s", req.SlideNum, err, string(out))
	}

	currentPath := basePath

	// ── Step 3: Overlay PNG (overlay.png for slide 1&3) ──
	overlayPath := findOverlay()
	if overlayPath != "" {
		overlaidPath := filepath.Join(slideDir, "ovr.mp4")
		ovrCmd := exec.Command(getFFmpegPath(), "-y",
			"-i", currentPath,
			"-i", overlayPath,
			"-filter_complex", fmt.Sprintf("[1:v]scale=%d:%d[ovr];[0:v][ovr]overlay=0:0", renderWidth, renderHeight),
			"-r", fmt.Sprintf("%d", renderFPS),
			"-c:v", "libx264", "-preset", renderPreset, "-crf", renderCRF,
			"-pix_fmt", "yuv420p", "-an",
			overlaidPath,
		)
		if out, err := ovrCmd.CombinedOutput(); err != nil {
			log.Printf("[Social] Slide %d: overlay gagal (lanjut tanpa): %v\n%s", req.SlideNum, err, string(out))
		} else {
			currentPath = overlaidPath
		}
	}

	// ── Step 4: Burn source label text ──
	sourceName := req.SourceName
	if sourceName == "" {
		sourceName = "Social Media"
	}
	srcText := escapeDrawtext(sourceName)

	textPath := filepath.Join(slideDir, "txt.mp4")
	vfText := fmt.Sprintf("drawtext=fontfile='%s':text='%s':fontcolor=0x333333:fontsize=28:x=200:y=1810",
		fontPath, srcText)

	txtCmd := exec.Command(getFFmpegPath(), "-y",
		"-i", currentPath,
		"-vf", vfText,
		"-r", fmt.Sprintf("%d", renderFPS),
		"-c:v", "libx264", "-preset", renderPreset, "-crf", renderCRF,
		"-pix_fmt", "yuv420p", "-an",
		textPath,
	)
	if out, err := txtCmd.CombinedOutput(); err != nil {
		log.Printf("[Social] Slide %d: text burn gagal (lanjut tanpa): %v\n%s", req.SlideNum, err, string(out))
	} else {
		currentPath = textPath
	}

	// ── Step 4b: Burn TTS subtitle text ──
	if req.TtsText != "" {
		subtitlePath := filepath.Join(slideDir, "subtitle.mp4")
		vfSubtitle := buildSubtitleFilter(fontPath, req.TtsText)
		subCmd := exec.Command(getFFmpegPath(), "-y",
			"-i", currentPath,
			"-vf", vfSubtitle,
			"-r", fmt.Sprintf("%d", renderFPS),
			"-c:v", "libx264", "-preset", renderPreset, "-crf", renderCRF,
			"-pix_fmt", "yuv420p", "-an",
			subtitlePath,
		)
		if out, err := subCmd.CombinedOutput(); err != nil {
			log.Printf("[Social] Slide %d: subtitle burn gagal (lanjut tanpa): %v\n%s", req.SlideNum, err, string(out))
		} else {
			currentPath = subtitlePath
			log.Printf("[Social] Slide %d: subtitle berhasil di-burn", req.SlideNum)
		}
	}

	// ── Step 5: Merge video + normalized audio ──
	finalPath := filepath.Join(slideDir, fmt.Sprintf("social_seg%d.mp4", req.SlideNum))
	mergeCmd := exec.Command(getFFmpegPath(), "-y",
		"-i", currentPath,
		"-i", normalizedAudioPath,
		"-t", durationStr,
		"-c:v", "copy",
		"-c:a", "copy",
		"-map", "0:v:0", "-map", "1:a:0",
		"-movflags", "+faststart",
		finalPath,
	)
	if out, err := mergeCmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("SocialSlide %d: merge video+audio gagal: %v\n%s", req.SlideNum, err, string(out))
	}

	dur := probeVideoDuration(finalPath)
	log.Printf("[Social] ✅ Slide %d selesai: %s (%.2fs)", req.SlideNum, finalPath, dur)

	return &SocialSlideResult{
		OutputPath: finalPath,
		Duration:   dur,
	}, nil
}

// ─── Slide 2: Full video with overlay_2.png only (no TTS) ───

// renderSocialSlide2 takes the original downloaded video, scales it to 1080x1920,
// applies overlay_2.png, and generates a silent audio track.
// Duration = full video duration.
func renderSocialSlide2(videoPath string, outputDir string, sourceName string) (string, float64, error) {
	fontPath := `C\:/Windows/Fonts/arial.ttf`

	// Probe original video duration
	origDur := probeVideoDuration(videoPath)
	if origDur <= 0 {
		origDur = 30.0
	}
	durationStr := fmt.Sprintf("%.3f", origDur)

	log.Printf("[Social] Slide 2: video utuh %.2fs dari %s", origDur, videoPath)

	// Scale/crop to 1080x1920
	vfScale := fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d",
		renderWidth, renderHeight, renderWidth, renderHeight)

	basePath := filepath.Join(outputDir, "s2_base.mp4")
	scaleCmd := exec.Command(getFFmpegPath(), "-y",
		"-i", videoPath,
		"-vf", vfScale,
		"-r", fmt.Sprintf("%d", renderFPS),
		"-c:v", "libx264", "-preset", renderPreset, "-crf", renderCRF,
		"-pix_fmt", "yuv420p", "-an",
		basePath,
	)
	if out, err := scaleCmd.CombinedOutput(); err != nil {
		return "", 0, fmt.Errorf("Slide2 scale gagal: %v\n%s", err, string(out))
	}

	currentPath := basePath

	// Apply overlay_2.png
	overlay2Path := findOverlay2()
	if overlay2Path != "" {
		overlaidPath := filepath.Join(outputDir, "s2_ovr.mp4")
		ovrCmd := exec.Command(getFFmpegPath(), "-y",
			"-i", currentPath,
			"-i", overlay2Path,
			"-filter_complex", fmt.Sprintf("[1:v]scale=%d:%d[ovr];[0:v][ovr]overlay=0:0", renderWidth, renderHeight),
			"-r", fmt.Sprintf("%d", renderFPS),
			"-c:v", "libx264", "-preset", renderPreset, "-crf", renderCRF,
			"-pix_fmt", "yuv420p", "-an",
			overlaidPath,
		)
		if out, err := ovrCmd.CombinedOutput(); err != nil {
			log.Printf("[Social] Slide 2: overlay_2 gagal (lanjut tanpa): %v\n%s", err, string(out))
		} else {
			currentPath = overlaidPath
		}
	} else {
		log.Printf("[Social] Slide 2: overlay_2.png tidak ditemukan, lanjut tanpa overlay")
	}

	// Burn source label
	if sourceName != "" {
		srcText := escapeDrawtext(sourceName)
		textPath := filepath.Join(outputDir, "s2_txt.mp4")
		vfText := fmt.Sprintf("drawtext=fontfile='%s':text='%s':fontcolor=0x333333:fontsize=28:x=200:y=1810",
			fontPath, srcText)
		txtCmd := exec.Command(getFFmpegPath(), "-y",
			"-i", currentPath,
			"-vf", vfText,
			"-r", fmt.Sprintf("%d", renderFPS),
			"-c:v", "libx264", "-preset", renderPreset, "-crf", renderCRF,
			"-pix_fmt", "yuv420p", "-an",
			textPath,
		)
		if out, err := txtCmd.CombinedOutput(); err != nil {
			log.Printf("[Social] Slide 2: text burn gagal: %v\n%s", err, string(out))
		} else {
			currentPath = textPath
		}
	}

	// Generate silent AAC audio matching duration
	silentPath := filepath.Join(outputDir, "s2_silent.m4a")
	silentCmd := exec.Command(getFFmpegPath(), "-y",
		"-f", "lavfi", "-i", fmt.Sprintf("anullsrc=r=%s:cl=mono", audioSampleRate),
		"-t", durationStr,
		"-c:a", "aac", "-b:a", audioBitrate,
		silentPath,
	)
	if out, err := silentCmd.CombinedOutput(); err != nil {
		return "", 0, fmt.Errorf("Slide2 silent audio gagal: %v\n%s", err, string(out))
	}

	// Merge video + silent audio
	finalPath := filepath.Join(outputDir, "s2_final.mp4")
	mergeCmd := exec.Command(getFFmpegPath(), "-y",
		"-i", currentPath,
		"-i", silentPath,
		"-t", durationStr,
		"-c:v", "copy", "-c:a", "copy",
		"-map", "0:v:0", "-map", "1:a:0",
		"-movflags", "+faststart",
		finalPath,
	)
	if out, err := mergeCmd.CombinedOutput(); err != nil {
		return "", 0, fmt.Errorf("Slide2 merge gagal: %v\n%s", err, string(out))
	}

	dur := probeVideoDuration(finalPath)
	log.Printf("[Social] ✅ Slide 2 selesai: %s (%.2fs)", finalPath, dur)
	return finalPath, dur, nil
}

// ─── Concat 3 Social Slides ───

// ConcatSocialSlides concatenates slide 1, slide 2 (full video), and slide 3
// into a single final video, then mixes in the local backsound.mp3.
func ConcatSocialSlides(req SocialConcatRequest) (string, error) {
	// Validate inputs
	if req.Slide1Path == "" || req.Slide3Path == "" {
		return "", fmt.Errorf("slide1_path dan slide3_path wajib diisi")
	}
	if req.Slide2VideoPath == "" {
		return "", fmt.Errorf("slide2_video_path wajib diisi")
	}
	for _, p := range []string{req.Slide1Path, req.Slide3Path, req.Slide2VideoPath} {
		if _, err := os.Stat(p); os.IsNotExist(err) {
			return "", fmt.Errorf("file tidak ditemukan: %s", p)
		}
	}

	tempDir := filepath.Join(os.TempDir(), "flashnews_social_concat_"+uuid.New().String())
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create concat dir: %v", err)
	}

	// ── Step 1: Render slide 2 (full video + overlay_2 + silent audio) ──
	log.Printf("[Social] Rendering slide 2 (full video)...")
	sourceName := platformFromPath(req.Slide2VideoPath)
	slide2Path, _, err := renderSocialSlide2(req.Slide2VideoPath, tempDir, sourceName)
	if err != nil {
		return "", fmt.Errorf("render slide 2 gagal: %v", err)
	}

	// ── Step 2: Concat 3 slides via concat file ──
	concatFile := filepath.Join(tempDir, "concat.txt")
	var buf strings.Builder
	for _, sp := range []string{req.Slide1Path, slide2Path, req.Slide3Path} {
		buf.WriteString(fmt.Sprintf("file '%s'\n", strings.ReplaceAll(sp, `\`, `/`)))
	}
	if err := os.WriteFile(concatFile, []byte(buf.String()), 0644); err != nil {
		return "", fmt.Errorf("failed to write concat file: %v", err)
	}
	log.Printf("[Social] Concat list:\n%s", buf.String())

	safeTitle := sanitizeFilename(req.TitleText)
	if safeTitle == "" {
		safeTitle = "social_video"
	}
	rawOutputPath := filepath.Join(tempDir, safeTitle+"_raw.mp4")

	concatCmd := exec.Command(getFFmpegPath(), "-y",
		"-f", "concat", "-safe", "0", "-i", concatFile,
		"-c", "copy",
		"-movflags", "+faststart",
		rawOutputPath,
	)
	if out, err := concatCmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("concat gagal: %v\n%s", err, string(out))
	}

	// ── Step 3: Mix local backsound ──
	outputPath := filepath.Join(tempDir, safeTitle+".mp4")
	backsoundPath := findLocalBacksound()

	if backsoundPath != "" {
		totalDur := probeVideoDuration(rawOutputPath)
		if totalDur <= 0 {
			totalDur = 30.0
		}
		durStr := fmt.Sprintf("%.3f", totalDur)

		vol := req.BacksoundVolume
		if vol <= 0 || vol > 1 {
			vol = 0.20 // 20% default (softer for reposted content)
		}
		volStr := fmt.Sprintf("%.2f", vol)

		log.Printf("[Social] Mixing backsound: %s (%.0f%% volume, total %.2fs)", backsoundPath, vol*100, totalDur)

		amixFilter := fmt.Sprintf(
			"[0:a]volume=1.0[tts];[1:a]volume=%s,aloop=loop=-1:size=2e+09[bg];[tts][bg]amix=inputs=2:duration=first:dropout_transition=3[aout]",
			volStr,
		)
		mixCmd := exec.Command(getFFmpegPath(), "-y",
			"-i", rawOutputPath,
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
		if mixOut, mixErr := mixCmd.CombinedOutput(); mixErr != nil {
			log.Printf("[Social] ⚠️ Backsound mix gagal, pakai video tanpa backsound: %v\n%s", mixErr, string(mixOut))
			os.Rename(rawOutputPath, outputPath)
		} else {
			log.Printf("[Social] ✅ Backsound di-mix %.0f%%", vol*100)
		}
	} else {
		log.Printf("[Social] ⚠️ backsound.mp3 tidak ditemukan, lanjut tanpa backsound")
		os.Rename(rawOutputPath, outputPath)
	}

	finalDur := probeVideoDuration(outputPath)
	log.Printf("[Social] ✅ Final video: %s (%.2fs total)", outputPath, finalDur)
	return outputPath, nil
}

// platformFromPath extracts a user-friendly platform name from a file path.
func platformFromPath(p string) string {
	lower := strings.ToLower(filepath.Base(p))
	if strings.HasPrefix(lower, "tiktok") {
		return "TikTok"
	}
	if strings.HasPrefix(lower, "instagram") {
		return "Instagram"
	}
	if strings.HasPrefix(lower, "youtube") {
		return "YouTube"
	}
	return "Social Media"
}

// buildSubtitleFilter builds an FFmpeg drawtext filter string for subtitle display.
// Text is word-wrapped at ~28 chars per line, max 3 lines, centered at bottom of frame.
// Style: white text, dark semi-transparent background box.
func buildSubtitleFilter(fontPath string, text string) string {
	const (
		charsPerLine = 28
		maxLines     = 3
		fontSize     = 46
		lineSpacing  = 60 // pixels between lines
		// Subtitle box positioned at bottom third of 1080x1920
		// Lines start at y=1560, 1620, 1680 for up to 3 lines
		baseY = 1560
	)

	lines := wrapSubtitleText(text, charsPerLine, maxLines)

	var filters []string
	for i, line := range lines {
		escaped := escapeDrawtext(line)
		y := baseY + i*lineSpacing
		filter := fmt.Sprintf(
			"drawtext=fontfile='%s':text='%s':fontcolor=white:fontsize=%d:x=(w-text_w)/2:y=%d:box=1:boxcolor=black@0.55:boxborderw=14:shadowcolor=black@0.8:shadowx=2:shadowy=2",
			fontPath, escaped, fontSize, y,
		)
		filters = append(filters, filter)
	}

	return strings.Join(filters, ",")
}

// wrapSubtitleText splits text into lines by word-wrapping at maxChars chars per line.
// Returns at most maxLines lines (remaining text is truncated with "...").
func wrapSubtitleText(text string, maxChars int, maxLines int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}

	var lines []string
	currentLine := ""

	for _, word := range words {
		wordLen := utf8.RuneCountInString(word)
		currentLen := utf8.RuneCountInString(currentLine)

		if currentLine == "" {
			currentLine = word
		} else if currentLen+1+wordLen <= maxChars {
			currentLine += " " + word
		} else {
			lines = append(lines, currentLine)
			if len(lines) >= maxLines {
				break
			}
			currentLine = word
		}
	}

	if currentLine != "" && len(lines) < maxLines {
		lines = append(lines, currentLine)
	}

	// Truncate last line if text was cut
	if len(lines) == maxLines {
		last := lines[maxLines-1]
		lastLen := utf8.RuneCountInString(last)
		if lastLen > maxChars-3 {
			// Truncate and add ellipsis
			runes := []rune(last)
			if len(runes) > maxChars-3 {
				lines[maxLines-1] = string(runes[:maxChars-3]) + "..."
			}
		}
	}

	return lines
}
