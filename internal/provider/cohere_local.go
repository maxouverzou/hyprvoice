package provider

// CohereLocalProvider runs open-weight Cohere models through CrispASR.
type CohereLocalProvider struct{}

func (*CohereLocalProvider) Name() string               { return "cohere-local" }
func (*CohereLocalProvider) RequiresAPIKey() bool       { return false }
func (*CohereLocalProvider) ValidateAPIKey(string) bool { return true }
func (*CohereLocalProvider) APIKeyURL() string          { return "" }
func (*CohereLocalProvider) IsLocal() bool              { return true }
func (*CohereLocalProvider) DefaultModel(t ModelType) string {
	if t == Transcription {
		return "cohere-transcribe-2.0-nano"
	}
	return ""
}
func (*CohereLocalProvider) Models() []Model {
	models := []Model{}
	for _, entry := range []struct{ id, name, filename, size string }{
		{"cohere-transcribe-2.0-nano", "Cohere Transcribe 2 Nano (local)", "cohere-transcribe-2-nano-q8_0.gguf", "504MB"},
		{"cohere-transcribe-2.0", "Cohere Transcribe 2 (local)", "cohere-transcribe-2-q8_0.gguf", "2.3GB"},
	} {
		models = append(models, Model{ID: entry.id, Name: entry.name,
			Description: "Offline Q8_0 via CrispASR; no keyword prompting",
			Type:        Transcription, SupportsBatch: true, Local: true, AdapterType: "cohere-local",
			SupportedLanguages: []string{"ar", "de", "el", "en", "es", "fr", "it", "ja", "ko", "nl", "pl", "pt", "vi", "zh"},
			DocsURL:            "https://huggingface.co/CohereLabs/" + entry.id,
			LocalInfo:          &LocalModelInfo{Filename: entry.filename, Size: entry.size, DownloadURL: "https://huggingface.co/cstr/" + entry.id + "-GGUF/resolve/main/" + entry.filename},
		})
	}
	return models
}
