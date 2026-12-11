package provider

import "testing"

func TestParakeetMetadata(t *testing.T) {
	p := GetProvider("parakeet-local")
	if p == nil || p.RequiresAPIKey() || !p.IsLocal() {
		t.Fatal("invalid provider")
	}
	m, err := GetModel(p.Name(), p.DefaultModel(Transcription))
	if err != nil {
		t.Fatal(err)
	}
	if !m.SupportsBatch || m.SupportsStreaming || !m.NeedsDownload() || m.LocalInfo.Filename != "parakeet-tdt-0.6b-v3-q4_k.gguf" {
		t.Fatalf("invalid model: %+v", m)
	}
}
