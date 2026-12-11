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

func TestParakeetLocalAdapter(t *testing.T) {
	dir := t.TempDir()
	temp := t.TempDir()
	t.Setenv("TMPDIR", temp)
	defer func() {
		entries, err := os.ReadDir(temp)
		if err != nil || len(entries) != 0 {
			t.Errorf("temporary files leaked: %v %v", entries, err)
		}
	}()
	t.Setenv("HOME", t.TempDir())
	modelPath := models.GetModelPath("parakeet-tdt-0.6b-v3")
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
 --transcript-mode|--vad|--lid-on-transcript) exit 1 ;;
 --lid-backend) shift; [ "$1" = "off" ]; lid=yes ;;
 --backend) shift; [ "$1" = "parakeet" ] ;;
 -f) shift; [ -s "$1" ] ;;
 esac
 shift
done
[ "$lid" = yes ]
printf '  Hello from Parakeet.\n' > "$output.txt"
`
	if err := os.WriteFile(filepath.Join(dir, "crispasr"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	a := &ParakeetLocalAdapter{config: Config{Model: "parakeet-tdt-0.6b-v3", Device: "vulkan", TranscriptMode: "stale"}}
	text, err := a.Transcribe(context.Background(), make([]byte, 3200))
	if err != nil || text != "Hello from Parakeet." {
		t.Fatalf("got %q, %v", text, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := a.Transcribe(ctx, []byte{0, 0}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
	for _, body := range []string{"exit 7", "exit 0"} {
		if err := os.WriteFile(filepath.Join(dir, "crispasr"), []byte("#!/bin/sh\n"+body+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
		if _, err := a.Transcribe(context.Background(), []byte{0, 0}); err == nil {
			t.Fatal("runtime failure or missing output accepted")
		}
	}
	a.config.Device = "invalid"
	if _, err := a.Transcribe(context.Background(), []byte{0, 0}); err == nil {
		t.Fatal("invalid device accepted")
	}
}

func TestParakeetLocalMissingDependencies(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	a := &ParakeetLocalAdapter{config: Config{Model: "parakeet-tdt-0.6b-v3"}}
	if text, err := a.Transcribe(context.Background(), nil); err != nil || text != "" {
		t.Fatalf("empty audio: %q, %v", text, err)
	}
	if _, err := a.Transcribe(context.Background(), []byte{0, 0}); err == nil || !strings.Contains(err.Error(), "crispasr not found") {
		t.Fatalf("missing runtime: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "crispasr"), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Transcribe(context.Background(), []byte{0, 0}); err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Fatalf("missing model: %v", err)
	}
}

func TestParakeetLocalDefaultModel(t *testing.T) {
	tr, err := NewTranscriber(Config{Provider: "parakeet-local"})
	if err != nil {
		t.Fatal(err)
	}
	a := tr.(*SimpleTranscriber).adapter.(*ParakeetLocalAdapter)
	if a.config.Model != "parakeet-tdt-0.6b-v3" {
		t.Fatalf("default model was not resolved: %q", a.config.Model)
	}
}

func TestParakeetLocalSelection(t *testing.T) {
	for _, model := range []string{"parakeet-tdt-0.6b-v3"} {
		cfg := Config{Provider: "parakeet-local", Model: model, Language: "fr"}
		if _, err := NewTranscriber(cfg); err != nil {
			t.Fatal(err)
		}
		cfg.Streaming = true
		if _, err := NewTranscriber(cfg); err == nil || !strings.Contains(err.Error(), "streaming") {
			t.Fatalf("expected streaming rejection, got %v", err)
		}
		cfg.Streaming = false
		cfg.Language = "ja"
		if _, err := NewTranscriber(cfg); err == nil {
			t.Fatal("unsupported language accepted")
		}
	}
}
