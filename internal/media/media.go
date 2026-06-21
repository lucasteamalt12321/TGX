package media

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"encoding/json"
)

type Service struct {
	client   interface{}
	cacheDir string
}

func New(cacheDir string) *Service {
	return &Service{
		cacheDir: cacheDir,
	}
}

type MediaInfo struct {
	ID       int64  `json:"id"`
	ChatID   int64  `json:"chat_id"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	MimeType string `json:"mime_type"`
	Path     string `json:"path,omitempty"`
}

type DownloadResult struct {
	Success bool       `json:"success"`
	File    *MediaInfo `json:"file,omitempty"`
	Error   string     `json:"error,omitempty"`
}

func (s *Service) DownloadFromURL(ctx context.Context, url string, outputPath string) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download: status %d", resp.StatusCode)
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return err
	}

	f, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(f, resp.Body)
	return err
}

func (s *Service) SaveToCache(data []byte, filename string) (string, error) {
	if err := os.MkdirAll(s.cacheDir, 0755); err != nil {
		return "", err
	}

	path := filepath.Join(s.cacheDir, filename)
	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", err
	}

	return path, nil
}

func (s *Service) ListLocal() ([]*MediaInfo, error) {
	var result []*MediaInfo

	err := filepath.Walk(s.cacheDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			result = append(result, &MediaInfo{
				Name: info.Name(),
				Size: info.Size(),
				Path: path,
			})
		}
		return nil
	})

	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	return result, nil
}

func (s *Service) PrintJSON(v interface{}) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
