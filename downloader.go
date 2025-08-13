package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

type FileDownloader interface {
	DownloadFile(fileURL, destDir string, allowedExtensions []string) (string, error)
}

type HTTPFileDownloader struct {
	client *http.Client
}

func NewFileDownloader() *HTTPFileDownloader {
	return &HTTPFileDownloader{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (d *HTTPFileDownloader) DownloadFile(fileURL, destDir string, allowedExtensions []string) (string, error) {
	parsedURL, err := url.Parse(fileURL)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}

	filename := path.Base(parsedURL.Path)
	if filename == "." || filename == "/" {
		return "", fmt.Errorf("cannot determine filename from URL")
	}

	ext := strings.ToLower(filepath.Ext(filename))
	if !d.isAllowedExtension(ext, allowedExtensions) {
		return "", fmt.Errorf("file extension %s is not allowed", ext)
	}

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	resp, err := d.client.Get(fileURL)
	if err != nil {
		return "", fmt.Errorf("failed to download file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP error: %d %s", resp.StatusCode, resp.Status)
	}

	timestamp := time.Now().Unix()
	name := fmt.Sprintf("%d_%s", timestamp, filename)
	filePath := filepath.Join(destDir, name)

	file, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	if err != nil {
		os.Remove(filePath)
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	return filePath, nil
}

func (d *HTTPFileDownloader) isAllowedExtension(ext string, allowedExtensions []string) bool {
	for _, allowed := range allowedExtensions {
		if ext == strings.ToLower(allowed) {
			return true
		}
	}
	return false
}
