package crawler

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// DownloadResult holds the outcome of a single file download.
type DownloadResult struct {
	URL   string
	Path  string
	Size  int64
	Error error
}

// DownloadFile downloads a file from fileURL and saves it under outputDir,
// preserving the directory structure relative to basePath.
// If the file already exists with the same size as reported by the server, the
// download is skipped. When the server does not report a Content-Length, the
// file is re-downloaded.
func DownloadFile(fileURL *url.URL, basePath, outputDir, userAgent string) DownloadResult {
	result := DownloadResult{URL: fileURL.String()}

	// Compute the relative path from basePath.
	relPath := strings.TrimPrefix(fileURL.Path, basePath)
	relPath = strings.TrimPrefix(relPath, "/")
	if relPath == "" {
		relPath = filepath.Base(fileURL.Path)
	}

	destPath := filepath.Join(outputDir, relPath)
	result.Path = destPath

	// Create parent directories.
	dir := filepath.Dir(destPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		result.Error = fmt.Errorf("creating directory %s: %w", dir, err)
		return result
	}

	// Make a HEAD request to check Content-Length for skip logic.
	client := &http.Client{}
	headReq, err := http.NewRequest(http.MethodHead, fileURL.String(), nil)
	if err != nil {
		result.Error = fmt.Errorf("creating HEAD request: %w", err)
		return result
	}
	headReq.Header.Set("User-Agent", userAgent)

	headResp, err := client.Do(headReq)
	if err == nil {
		headResp.Body.Close()
		remoteSize := headResp.ContentLength

		// Check if file already exists with the same size.
		if remoteSize > 0 {
			if info, statErr := os.Stat(destPath); statErr == nil {
				if info.Size() == remoteSize {
					result.Size = info.Size()
					fmt.Printf("  SKIP  %s (already exists, %s)\n", relPath, formatSize(result.Size))
					return result
				}
			}
		}
	}

	// Download the file.
	req, err := http.NewRequest(http.MethodGet, fileURL.String(), nil)
	if err != nil {
		result.Error = fmt.Errorf("creating GET request: %w", err)
		return result
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		result.Error = fmt.Errorf("downloading %s: %w", fileURL, err)
		return result
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		result.Error = fmt.Errorf("downloading %s: HTTP %d", fileURL, resp.StatusCode)
		return result
	}

	// Create the destination file.
	f, err := os.Create(destPath)
	if err != nil {
		result.Error = fmt.Errorf("creating file %s: %w", destPath, err)
		return result
	}
	defer f.Close()

	// Copy with progress indication.
	totalStr := ""
	if resp.ContentLength > 0 {
		totalStr = formatSize(resp.ContentLength)
	}

	written, err := io.Copy(f, resp.Body)
	if err != nil {
		result.Error = fmt.Errorf("writing file %s: %w", destPath, err)
		return result
	}

	result.Size = written
	if totalStr != "" {
		fmt.Printf("  DOWN  %s (%s)\n", relPath, totalStr)
	} else {
		fmt.Printf("  DOWN  %s (%s)\n", relPath, formatSize(written))
	}

	return result
}

// formatSize returns a human-readable file size string.
func formatSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)

	switch {
	case bytes >= GB:
		return strconv.FormatFloat(float64(bytes)/float64(GB), 'f', 2, 64) + " GB"
	case bytes >= MB:
		return strconv.FormatFloat(float64(bytes)/float64(MB), 'f', 2, 64) + " MB"
	case bytes >= KB:
		return strconv.FormatFloat(float64(bytes)/float64(KB), 'f', 2, 64) + " KB"
	default:
		return strconv.FormatInt(bytes, 10) + " B"
	}
}
