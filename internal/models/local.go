// Package models manages downloaded local models independently of their runtime.
package models

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/leonardotrapani/hyprvoice/internal/models/whisper"
	"github.com/leonardotrapani/hyprvoice/internal/provider"
)

func GetModelPath(id string) string {
	m, p, err := provider.FindModelByID(id)
	if err != nil || !m.NeedsDownload() {
		return ""
	}
	if p.Name() == provider.ProviderWhisperCpp {
		return whisper.GetModelPath(id)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share", "hyprvoice", "models", p.Name(), m.LocalInfo.Filename)
}

func IsInstalled(id string) bool {
	path := GetModelPath(id)
	info, err := os.Stat(path)
	return path != "" && err == nil && info.Mode().IsRegular() && info.Size() > 0
}

func Remove(id string) error {
	if !IsInstalled(id) {
		return fmt.Errorf("model not installed: %s", id)
	}
	return os.Remove(GetModelPath(id))
}

func Download(ctx context.Context, id string, progress func(int64, int64)) error {
	m, _, err := provider.FindModelByID(id)
	if err != nil {
		return err
	}
	if !m.NeedsDownload() {
		return fmt.Errorf("model is not downloadable: %s", id)
	}
	dest := GetModelPath(id)
	if dest == "" {
		return fmt.Errorf("cannot determine model path: %s", id)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(dest), ".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.LocalInfo.DownloadURL, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: %s", resp.Status)
	}
	var downloaded int64
	buf := make([]byte, 32768)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, err := file.Write(buf[:n]); err != nil {
				return err
			}
			downloaded += int64(n)
			if progress != nil {
				progress(downloaded, resp.ContentLength)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
	}
	if downloaded == 0 {
		return fmt.Errorf("download was empty")
	}
	if resp.ContentLength >= 0 && downloaded != resp.ContentLength {
		return io.ErrUnexpectedEOF
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), dest)
}
