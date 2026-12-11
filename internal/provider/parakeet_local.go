package provider

// ParakeetLocalProvider uses the packaged CrispASR Parakeet backend.
type ParakeetLocalProvider struct{}

func (*ParakeetLocalProvider) Name() string               { return "parakeet-local" }
func (*ParakeetLocalProvider) RequiresAPIKey() bool       { return false }
func (*ParakeetLocalProvider) ValidateAPIKey(string) bool { return true }
func (*ParakeetLocalProvider) APIKeyURL() string          { return "" }
func (*ParakeetLocalProvider) IsLocal() bool              { return true }
func (*ParakeetLocalProvider) DefaultModel(t ModelType) string {
	if t == Transcription {
		return "parakeet-tdt-0.6b-v3"
	}
	return ""
}
func (*ParakeetLocalProvider) Models() []Model {
	return []Model{{ID: "parakeet-tdt-0.6b-v3", Name: "Parakeet TDT 0.6B v3 (local)",
		Description: "Offline Q4_K via CrispASR; CC-BY-4.0; no forced-language guarantee",
		Type:        Transcription, SupportsBatch: true, Local: true, AdapterType: "parakeet-local",
		SupportedLanguages: []string{"bg", "cs", "da", "de", "el", "en", "es", "et", "fi", "fr", "hr", "hu", "it", "lt", "lv", "mt", "nl", "pl", "pt", "ro", "ru", "sk", "sl", "sv", "uk"},
		DocsURL:            "https://huggingface.co/cstr/parakeet-tdt-0.6b-v3-GGUF",
		LocalInfo:          &LocalModelInfo{Filename: "parakeet-tdt-0.6b-v3-q4_k.gguf", Size: "418MB", DownloadURL: "https://huggingface.co/cstr/parakeet-tdt-0.6b-v3-GGUF/resolve/main/parakeet-tdt-0.6b-v3-q4_k.gguf"}}}
}
