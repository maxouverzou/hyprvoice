package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestCohereLocalConfig(t *testing.T) {
	cfg := DefaultConfig()
	cfg.LLM.Enabled = false
	cfg.Notifications.Type = "none"
	cfg.Transcription = TranscriptionConfig{Provider: "cohere-local", Model: "cohere-transcribe-2.0-nano", Language: "fr", Device: "vulkan", TranscriptMode: "verbatim"}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	runtime := cfg.ToTranscriberConfig()
	if runtime.Device != "vulkan" || runtime.TranscriptMode != "verbatim" {
		t.Fatal("local settings lost in conversion")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path, err := GetConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := Save(cfg); err != nil {
		t.Fatal(err)
	}
	var saved Config
	if _, err := toml.DecodeFile(path, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Transcription != cfg.Transcription {
		t.Fatalf("settings lost in save: %+v", saved.Transcription)
	}
	cfg.Transcription.Device = "cuda"
	if cfg.Validate() == nil {
		t.Fatal("invalid device accepted")
	}
	cfg.Transcription.Device = "vulkan"
	cfg.Transcription.TranscriptMode = "invalid"
	if cfg.Validate() == nil {
		t.Fatal("invalid transcript mode accepted")
	}
	cfg.Transcription.TranscriptMode = "clean"
	cfg.Transcription.Streaming = true
	if cfg.Validate() == nil {
		t.Fatal("streaming accepted")
	}
}
