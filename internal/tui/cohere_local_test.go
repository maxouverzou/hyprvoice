package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leonardotrapani/hyprvoice/internal/config"
	"github.com/leonardotrapani/hyprvoice/internal/models"
)

func TestCohereRuntimeDiscovery(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	check := func(want string) {
		t.Helper()
		for _, opt := range buildVoiceProviderOptions(config.DefaultConfig()) {
			if opt.value == want {
				return
			}
		}
		t.Fatalf("missing provider option: %s", want)
	}
	check("cohere-local-disabled")
	if err := os.WriteFile(filepath.Join(dir, "crispasr"), []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	check("cohere-local")
}

func TestCohereModelInstalledStatus(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	const id = "cohere-transcribe-2.0-nano"
	options := getTranscriptionModelOptions("cohere-local")
	if len(options) != 2 || !strings.Contains(options[0].Desc, "not installed") {
		t.Fatalf("unexpected options: %+v", options)
	}
	path := models.GetModelPath(id)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("model"), 0600); err != nil {
		t.Fatal(err)
	}
	options = getTranscriptionModelOptions("cohere-local")
	if strings.Contains(options[0].Desc, "not installed") {
		t.Fatal("installed model not recognized")
	}
}
