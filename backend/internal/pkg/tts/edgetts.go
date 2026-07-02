package tts

import (
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// edgeTTSVoices adalah daftar voice Indonesia yang tersedia di Microsoft Edge TTS.
// Digunakan untuk validasi dan listing di Settings UI.
var EdgeTTSVoices = []struct {
	Name   string
	Label  string
	Gender string
}{
	{"id-ID-ArdiNeural", "Ardi — Pria Indonesia (Natural)", "Male"},
	{"id-ID-GadisNeural", "Gadis — Wanita Indonesia (Natural)", "Female"},
	{"en-US-GuyNeural", "Guy (EN) — Pria Amerika", "Male"},
	{"en-US-JennyNeural", "Jenny (EN) — Wanita Amerika", "Female"},
	{"en-GB-RyanNeural", "Ryan (EN-GB) — Pria Inggris", "Male"},
}

// findNodePath mencari binary node.js yang tersedia.
func findNodePath() string {
	for _, name := range []string{"node", "node.exe"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}

// findEdgeTTSScript mencari script edge-tts.js di direktori tools.
func findEdgeTTSScript() string {
	candidates := []string{
		filepath.Join(".", "tools", "edge-tts.js"),
		filepath.Join("..", "tools", "edge-tts.js"),
	}
	// Coba relatif dari executable
	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		candidates = append(candidates,
			filepath.Join(exeDir, "tools", "edge-tts.js"),
			filepath.Join(exeDir, "..", "tools", "edge-tts.js"),
		)
	}

	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			abs, _ := filepath.Abs(p)
			return abs
		}
	}
	return ""
}

// generateWithEdgeTTS calls Microsoft Edge TTS via Node.js subprocess.
// Returns base64-encoded MP3 audio on success.
// Requires Node.js and edge-tts-universal npm package installed in tools/.
func generateWithEdgeTTS(text string) (string, error) {
	nodePath := findNodePath()
	if nodePath == "" {
		return "", fmt.Errorf("Edge TTS: Node.js tidak ditemukan di PATH, skip")
	}

	scriptPath := findEdgeTTSScript()
	if scriptPath == "" {
		return "", fmt.Errorf("Edge TTS: edge-tts.js tidak ditemukan di tools/, skip")
	}

	voice := GetConfig().EdgeTTSVoice
	if voice == "" {
		voice = "id-ID-ArdiNeural"
	}

	log.Printf("[TTS] Edge TTS: menggunakan voice %s, Node.js: %s", voice, nodePath)

	// Batasi timeout untuk subprocess
	cmd := exec.Command(nodePath, scriptPath, voice)
	cmd.Stdin = strings.NewReader(text)

	// Set timeout via channel
	done := make(chan struct{})
	var output []byte
	var cmdErr error

	go func() {
		output, cmdErr = cmd.Output()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(30 * time.Second):
		cmd.Process.Kill()
		return "", fmt.Errorf("Edge TTS: timeout setelah 30 detik")
	}

	if cmdErr != nil {
		stderrMsg := ""
		if exitErr, ok := cmdErr.(*exec.ExitError); ok {
			stderrMsg = string(exitErr.Stderr)
		}
		return "", fmt.Errorf("Edge TTS subprocess gagal: %v — %s", cmdErr, stderrMsg)
	}

	// Output dari script adalah base64 audio string
	b64 := strings.TrimSpace(string(output))
	if b64 == "" {
		return "", fmt.Errorf("Edge TTS: tidak ada output audio dari subprocess")
	}

	// Validasi apakah output valid base64
	if _, err := base64.StdEncoding.DecodeString(b64); err != nil {
		return "", fmt.Errorf("Edge TTS: output bukan base64 valid: %v", err)
	}

	log.Printf("[TTS] ✅ Edge TTS audio generated, voice %s (%d chars b64)", voice, len(b64))
	return b64, nil
}
