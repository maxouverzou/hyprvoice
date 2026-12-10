package transcriber

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/leonardotrapani/hyprvoice/internal/models"
)

// CohereLocalAdapter runs batch inference in a private temporary directory.
// Model setup is explicit; transcription never downloads weights.
type CohereLocalAdapter struct{ config Config }

func (a *CohereLocalAdapter) Transcribe(ctx context.Context, audio []byte) (string, error) {
	if len(audio) == 0 {
		return "", nil
	}
	binary, err := exec.LookPath("crispasr")
	if err != nil {
		return "", fmt.Errorf("crispasr not found: install the CrispASR runtime: %w", err)
	}
	modelPath := models.GetModelPath(a.config.Model)
	if !models.IsInstalled(a.config.Model) {
		return "", fmt.Errorf("model %s is not installed: run hyprvoice model download %s", a.config.Model, a.config.Model)
	}
	device := a.config.Device
	if device == "" {
		device = "cpu"
	}
	if device != "cpu" && device != "vulkan" && device != "auto" {
		return "", fmt.Errorf("invalid Cohere device: %s", device)
	}
	mode := a.config.TranscriptMode
	if mode == "" {
		mode = "clean"
	}
	if mode != "clean" && mode != "verbatim" {
		return "", fmt.Errorf("invalid Cohere transcript mode: %s", mode)
	}
	wav, err := convertToWAV(audio)
	if err != nil {
		return "", fmt.Errorf("convert to WAV: %w", err)
	}
	dir, err := os.MkdirTemp("", "hyprvoice-cohere-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	input, output := filepath.Join(dir, "audio.wav"), filepath.Join(dir, "transcript")
	if err := os.WriteFile(input, wav, 0600); err != nil {
		return "", err
	}
	lang := a.config.Language
	if lang == "" {
		lang = "auto"
	}
	args := []string{"--backend", "cohere_v2", "-m", modelPath, "-f", input, "-l", lang, "--gpu-backend", device, "--transcript-mode", mode, "-otxt", "-of", output}
	if a.config.Threads > 0 {
		args = append(args, "-t", strconv.Itoa(a.config.Threads))
	}
	logs, err := exec.CommandContext(ctx, binary, args...).CombinedOutput()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return "", fmt.Errorf("CrispASR failed: %w: %s", err, strings.TrimSpace(string(logs)))
	}
	text, err := os.ReadFile(output + ".txt")
	if err != nil {
		return "", fmt.Errorf("read CrispASR transcript: %w", err)
	}
	return strings.TrimSpace(string(text)), nil
}
