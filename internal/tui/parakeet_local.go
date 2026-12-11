package tui

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"sync"
	"time"
)

var parakeetProbeCache sync.Map

// Cache by resolved executable identity, not PATH alone: replacing a runtime
// (including test fakes) must not preserve an earlier failure.
func parakeetAvailable() bool {
	binary, err := exec.LookPath("crispasr")
	if err != nil {
		return false
	}
	info, err := os.Stat(binary)
	if err != nil {
		return false
	}
	key := struct {
		path     string
		size     int64
		modified time.Time
	}{binary, info.Size(), info.ModTime()}
	if value, ok := parakeetProbeCache.Load(key); ok {
		return value.(bool)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, binary, "--list-backends-json").Output()
	var result struct {
		Backends []struct {
			Name string `json:"name"`
		} `json:"backends"`
	}
	available := false
	if err == nil && json.Unmarshal(data, &result) == nil {
		for _, backend := range result.Backends {
			if backend.Name == "parakeet" {
				available = true
			}
		}
	}
	parakeetProbeCache.Store(key, available)
	return available
}
