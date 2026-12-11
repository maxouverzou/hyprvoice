package tui

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParakeetRuntime(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	if parakeetAvailable() {
		t.Fatal("missing runtime accepted")
	}
	p := filepath.Join(dir, "crispasr")
	for _, tc := range []struct {
		body string
		want bool
	}{
		{"exit 1", false},
		{"echo '{\"backends\":[{\"name\":\"parakeet\"}]}'", true},
		{"echo '{\"backends\":[{\"name\":\"whisper\"}]}'", false},
	} {
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"+tc.body+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
		if got := parakeetAvailable(); got != tc.want {
			t.Fatalf("availability %v want %v", got, tc.want)
		}
	}
}
