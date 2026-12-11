package config

import "testing"

func TestParakeetLocalConfig(t *testing.T) {
	c := DefaultConfig()
	c.LLM.Enabled = false
	c.Notifications.Type = "none"
	c.Transcription = TranscriptionConfig{Provider: "parakeet-local", Model: "parakeet-tdt-0.6b-v3", Language: "fr", TranscriptMode: "stale"}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if c.ToTranscriberConfig().TranscriptMode != "stale" {
		t.Fatal("stale Cohere setting lost")
	}
	c.Transcription.Device = "cuda"
	if c.Validate() == nil {
		t.Fatal("invalid device accepted")
	}
	c.Transcription.Device = "cpu"
	c.Transcription.Streaming = true
	if c.Validate() == nil {
		t.Fatal("streaming accepted")
	}
}
