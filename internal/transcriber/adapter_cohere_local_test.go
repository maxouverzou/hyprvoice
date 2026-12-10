package transcriber

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leonardotrapani/hyprvoice/internal/models"
)

func TestCohereLocalAdapter(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	modelPath := models.GetModelPath("cohere-transcribe-2.0-nano")
	if err := os.MkdirAll(filepath.Dir(modelPath), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(modelPath, []byte("test model"), 0600); err != nil {
		t.Fatal(err)
	}
	script := `#!/bin/sh
set -eu
while [ "$#" -gt 0 ]; do
 case "$1" in
 -of) shift; output="$1" ;;
 -m) shift; [ -s "$1" ] ;;
 --hf-repo|--hf-file|--auto-download) exit 1 ;;
 --gpu-backend) shift; [ "$1" = "vulkan" ] ;;
 --transcript-mode) shift; [ "$1" = "clean" ] ;;
 -f) shift; [ -s "$1" ] ;;
 esac
 shift
done
printf '  Hello from Nano.\n' > "$output.txt"
`
	if err := os.WriteFile(filepath.Join(dir, "crispasr"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	a := &CohereLocalAdapter{config: Config{Model: "cohere-transcribe-2.0-nano", Device: "vulkan"}}
	text, err := a.Transcribe(context.Background(), make([]byte, 3200))
	if err != nil || text != "Hello from Nano." {
		t.Fatalf("got %q, %v", text, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := a.Transcribe(ctx, []byte{0, 0}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
	a.config.Device = "invalid"
	if _, err := a.Transcribe(context.Background(), []byte{0, 0}); err == nil {
		t.Fatal("invalid device accepted")
	}
}

func TestCohereLocalSelection(t *testing.T) {
	for _, model := range []string{"cohere-transcribe-2.0-nano", "cohere-transcribe-2.0"} {
		cfg := Config{Provider: "cohere-local", Model: model, Language: "fr"}
		if _, err := NewTranscriber(cfg); err != nil {
			t.Fatal(err)
		}
		cfg.Streaming = true
		if _, err := NewTranscriber(cfg); err == nil || !strings.Contains(err.Error(), "streaming") {
			t.Fatalf("expected streaming rejection, got %v", err)
		}
		cfg.Streaming = false
		cfg.Language = "ru"
		if _, err := NewTranscriber(cfg); err == nil {
			t.Fatal("unsupported language accepted")
		}
	}
}

// Opt-in real inference; no downloads or GPU access in ordinary tests.
func TestCohereLocalInference(t *testing.T) {
	if os.Getenv("HYPRVOICE_TEST_COHERE") != "1" {
		t.Skip("download Nano and set HYPRVOICE_TEST_COHERE=1 to run local inference")
	}
	wav, err := os.ReadFile("../../testdata/sample.wav")
	if err != nil {
		t.Fatal(err)
	}
	for _, device := range []string{"cpu", "vulkan"} {
		t.Run(device, func(t *testing.T) {
			a := &CohereLocalAdapter{config: Config{Model: "cohere-transcribe-2.0-nano", Device: device, Language: "en"}}
			text, err := a.Transcribe(context.Background(), wav[44:])
			if err != nil || text == "" {
				t.Fatalf("transcription: %q, %v", text, err)
			}
			t.Log(text)
		})
	}
}
