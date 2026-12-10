package models

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/leonardotrapani/hyprvoice/internal/models/whisper"
	"github.com/leonardotrapani/hyprvoice/internal/provider"
)

type testProvider struct {
	provider.CohereLocalProvider
	url string
}

func (p testProvider) Models() []provider.Model {
	catalog := p.CohereLocalProvider.Models()
	for i := range catalog {
		catalog[i].LocalInfo.DownloadURL = p.url
	}
	return catalog
}

func TestLocalModelLifecycle(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("model weights")) }))
	defer server.Close()
	original := provider.GetProvider("cohere-local")
	provider.Register(&testProvider{url: server.URL})
	defer provider.Register(original)
	const id = "cohere-transcribe-2.0-nano"
	if IsInstalled(id) {
		t.Fatal("unexpected installed model")
	}
	var progress int64
	if err := Download(context.Background(), id, func(n, total int64) { progress = n }); err != nil {
		t.Fatal(err)
	}
	if !IsInstalled(id) || progress != 13 {
		t.Fatal("download not tracked")
	}
	if err := Remove(id); err != nil {
		t.Fatal(err)
	}
	if IsInstalled(id) {
		t.Fatal("remove failed")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if Download(ctx, id, nil) == nil {
		t.Fatal("cancelled download succeeded")
	}
	if IsInstalled(id) {
		t.Fatal("partial download installed")
	}
	leftovers, _ := filepath.Glob(filepath.Join(filepath.Dir(GetModelPath(id)), ".download-*"))
	if len(leftovers) != 0 {
		t.Fatal("temporary downloads leaked")
	}
	if GetModelPath("base.en") != whisper.GetModelPath("base.en") {
		t.Fatal("legacy Whisper location changed")
	}
	if Download(context.Background(), "whisper-1", nil) == nil {
		t.Fatal("cloud model accepted")
	}
	if _, err := os.Stat(GetModelPath(id)); !os.IsNotExist(err) {
		t.Fatal("cancelled model present")
	}
}
