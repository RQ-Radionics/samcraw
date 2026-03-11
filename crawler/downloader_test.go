package crawler

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

// --- formatSize tests ---

func TestFormatSize_Bytes(t *testing.T) {
	tests := []struct {
		input int64
		want  string
	}{
		{0, "0 B"},
		{1, "1 B"},
		{512, "512 B"},
		{1023, "1023 B"},
	}
	for _, tt := range tests {
		got := formatSize(tt.input)
		if got != tt.want {
			t.Errorf("formatSize(%d) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestFormatSize_Kilobytes(t *testing.T) {
	tests := []struct {
		input int64
		want  string
	}{
		{1024, "1.00 KB"},
		{1536, "1.50 KB"},
		{10240, "10.00 KB"},
		{1048575, "1024.00 KB"}, // Just under 1 MB
	}
	for _, tt := range tests {
		got := formatSize(tt.input)
		if got != tt.want {
			t.Errorf("formatSize(%d) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestFormatSize_Megabytes(t *testing.T) {
	tests := []struct {
		input int64
		want  string
	}{
		{1048576, "1.00 MB"},       // 1 MB
		{5242880, "5.00 MB"},       // 5 MB
		{1073741823, "1024.00 MB"}, // Just under 1 GB
	}
	for _, tt := range tests {
		got := formatSize(tt.input)
		if got != tt.want {
			t.Errorf("formatSize(%d) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestFormatSize_Gigabytes(t *testing.T) {
	tests := []struct {
		input int64
		want  string
	}{
		{1073741824, "1.00 GB"},   // 1 GB
		{2147483648, "2.00 GB"},   // 2 GB
		{10737418240, "10.00 GB"}, // 10 GB
	}
	for _, tt := range tests {
		got := formatSize(tt.input)
		if got != tt.want {
			t.Errorf("formatSize(%d) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

// --- DownloadFile tests ---

func TestDownloadFile_Success(t *testing.T) {
	fileContent := "this is test zip content"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/files/archive.zip" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Length", "24")
		write(w, fileContent)
	}))
	defer server.Close()

	outputDir := t.TempDir()
	fileURL, _ := url.Parse(server.URL + "/files/archive.zip")

	result := DownloadFile(fileURL, "/files/", outputDir, "test-agent/1.0")

	if result.Error != nil {
		t.Fatalf("DownloadFile returned error: %v", result.Error)
	}
	if result.Size != int64(len(fileContent)) {
		t.Errorf("result.Size = %d, want %d", result.Size, len(fileContent))
	}

	// Verify the file was created.
	destPath := filepath.Join(outputDir, "archive.zip")
	data, err := os.ReadFile(destPath)
	if err != nil {
		t.Fatalf("failed to read downloaded file: %v", err)
	}
	if string(data) != fileContent {
		t.Errorf("file content = %q, want %q", string(data), fileContent)
	}
}

func TestDownloadFile_NestedPath(t *testing.T) {
	fileContent := "nested file content"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/files/deep/sub/archive.tar.gz" {
			http.NotFound(w, r)
			return
		}
		write(w, fileContent)
	}))
	defer server.Close()

	outputDir := t.TempDir()
	fileURL, _ := url.Parse(server.URL + "/files/deep/sub/archive.tar.gz")

	result := DownloadFile(fileURL, "/files/", outputDir, "test-agent/1.0")

	if result.Error != nil {
		t.Fatalf("DownloadFile returned error: %v", result.Error)
	}

	// Verify nested directory structure was created.
	destPath := filepath.Join(outputDir, "deep", "sub", "archive.tar.gz")
	if _, err := os.Stat(destPath); os.IsNotExist(err) {
		t.Errorf("expected file at %q, but it doesn't exist", destPath)
	}
}

func TestDownloadFile_SkipExistingSameSize(t *testing.T) {
	fileContent := "existing content"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/files/existing.zip" {
			http.NotFound(w, r)
			return
		}
		switch r.Method {
		case http.MethodHead:
			w.Header().Set("Content-Length", "16")
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			// Should not reach here if skip works.
			t.Error("GET request was made despite file existing with same size")
			write(w, fileContent)
		}
	}))
	defer server.Close()

	outputDir := t.TempDir()

	// Pre-create the file with the same content (same size).
	destPath := filepath.Join(outputDir, "existing.zip")
	if err := os.WriteFile(destPath, []byte(fileContent), 0o644); err != nil {
		t.Fatalf("failed to create pre-existing file: %v", err)
	}

	fileURL, _ := url.Parse(server.URL + "/files/existing.zip")
	result := DownloadFile(fileURL, "/files/", outputDir, "test-agent/1.0")

	if result.Error != nil {
		t.Fatalf("DownloadFile returned error: %v", result.Error)
	}
	if result.Size != int64(len(fileContent)) {
		t.Errorf("result.Size = %d, want %d", result.Size, len(fileContent))
	}
}

func TestDownloadFile_RedownloadDifferentSize(t *testing.T) {
	newContent := "new and updated content!!"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/files/updated.zip" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Length", "25")
		write(w, newContent)
	}))
	defer server.Close()

	outputDir := t.TempDir()

	// Pre-create the file with DIFFERENT size.
	destPath := filepath.Join(outputDir, "updated.zip")
	if err := os.WriteFile(destPath, []byte("old"), 0o644); err != nil {
		t.Fatalf("failed to create pre-existing file: %v", err)
	}

	fileURL, _ := url.Parse(server.URL + "/files/updated.zip")
	result := DownloadFile(fileURL, "/files/", outputDir, "test-agent/1.0")

	if result.Error != nil {
		t.Fatalf("DownloadFile returned error: %v", result.Error)
	}
	if result.Size != int64(len(newContent)) {
		t.Errorf("result.Size = %d, want %d", result.Size, len(newContent))
	}

	// Verify file was overwritten.
	data, err := os.ReadFile(destPath)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}
	if string(data) != newContent {
		t.Errorf("file content = %q, want %q", string(data), newContent)
	}
}

func TestDownloadFile_HTTP404(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer server.Close()

	outputDir := t.TempDir()
	fileURL, _ := url.Parse(server.URL + "/files/missing.zip")

	result := DownloadFile(fileURL, "/files/", outputDir, "test-agent/1.0")

	if result.Error == nil {
		t.Error("expected error for 404 response, got nil")
	}
}

func TestDownloadFile_HTTP500(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	outputDir := t.TempDir()
	fileURL, _ := url.Parse(server.URL + "/files/error.zip")

	result := DownloadFile(fileURL, "/files/", outputDir, "test-agent/1.0")

	if result.Error == nil {
		t.Error("expected error for 500 response, got nil")
	}
}

func TestDownloadFile_ConnectionRefused(t *testing.T) {
	outputDir := t.TempDir()
	// Use a port that's almost certainly not listening.
	fileURL, _ := url.Parse("http://127.0.0.1:1/files/nope.zip")

	result := DownloadFile(fileURL, "/files/", outputDir, "test-agent/1.0")

	if result.Error == nil {
		t.Error("expected error for connection refused, got nil")
	}
}

func TestDownloadFile_UserAgentSent(t *testing.T) {
	var receivedUA string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedUA = r.Header.Get("User-Agent")
		write(w, "data")
	}))
	defer server.Close()

	outputDir := t.TempDir()
	fileURL, _ := url.Parse(server.URL + "/files/agent-test.zip")

	DownloadFile(fileURL, "/files/", outputDir, "custom-agent/2.0")

	if receivedUA != "custom-agent/2.0" {
		t.Errorf("User-Agent = %q, want %q", receivedUA, "custom-agent/2.0")
	}
}

func TestDownloadFile_ResultFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		write(w, "content")
	}))
	defer server.Close()

	outputDir := t.TempDir()
	fileURL, _ := url.Parse(server.URL + "/files/result.zip")

	result := DownloadFile(fileURL, "/files/", outputDir, "test/1.0")

	if result.URL != fileURL.String() {
		t.Errorf("result.URL = %q, want %q", result.URL, fileURL.String())
	}
	expectedPath := filepath.Join(outputDir, "result.zip")
	if result.Path != expectedPath {
		t.Errorf("result.Path = %q, want %q", result.Path, expectedPath)
	}
}

func TestDownloadFile_EmptyRelPath(t *testing.T) {
	// When the file path equals the base path, relPath becomes empty.
	// In that case, it should fall back to filepath.Base.
	fileContent := "root file"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		write(w, fileContent)
	}))
	defer server.Close()

	outputDir := t.TempDir()
	fileURL, _ := url.Parse(server.URL + "/files/")

	result := DownloadFile(fileURL, "/files/", outputDir, "test/1.0")

	// Should not error even with edge-case path.
	if result.Error != nil {
		t.Fatalf("DownloadFile returned error: %v", result.Error)
	}
}

func TestDownloadFile_NoContentLengthHeader(t *testing.T) {
	// Server does not send Content-Length header.
	fileContent := "chunked data here"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			// No Content-Length.
			w.WriteHeader(http.StatusOK)
			return
		}
		// Flushing without setting Content-Length.
		write(w, fileContent)
	}))
	defer server.Close()

	outputDir := t.TempDir()
	fileURL, _ := url.Parse(server.URL + "/files/chunked.zip")

	result := DownloadFile(fileURL, "/files/", outputDir, "test/1.0")

	if result.Error != nil {
		t.Fatalf("DownloadFile returned error: %v", result.Error)
	}
	if result.Size != int64(len(fileContent)) {
		t.Errorf("result.Size = %d, want %d", result.Size, len(fileContent))
	}
}

func TestDownloadFile_ReadOnlyOutputDir(t *testing.T) {
	// Attempt to write to a read-only directory should return an error.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		write(w, "data")
	}))
	defer server.Close()

	// Create a read-only directory.
	outputDir := t.TempDir()
	readOnlyDir := filepath.Join(outputDir, "readonly")
	if err := os.MkdirAll(readOnlyDir, 0o555); err != nil {
		t.Fatalf("failed to create read-only dir: %v", err)
	}
	// Attempt to write a file inside a subdirectory that doesn't exist
	// under the read-only dir.
	fileURL, _ := url.Parse(server.URL + "/files/sub/test.zip")

	result := DownloadFile(fileURL, "/files/", readOnlyDir, "test/1.0")

	if result.Error == nil {
		t.Error("expected error when output directory is read-only, got nil")
	}
}

func TestDownloadFile_HeadRequestFails(t *testing.T) {
	// Server that fails HEAD but succeeds GET.
	fileContent := "head-fail data"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		write(w, fileContent)
	}))
	defer server.Close()

	outputDir := t.TempDir()
	fileURL, _ := url.Parse(server.URL + "/files/headfail.zip")

	result := DownloadFile(fileURL, "/files/", outputDir, "test/1.0")

	if result.Error != nil {
		t.Fatalf("DownloadFile returned error: %v", result.Error)
	}
	if result.Size != int64(len(fileContent)) {
		t.Errorf("result.Size = %d, want %d", result.Size, len(fileContent))
	}
}

func TestDownloadFile_WithContentLengthOnGET(t *testing.T) {
	// Test the branch where resp.ContentLength > 0 on GET (totalStr is set).
	fileContent := "test data with known length"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "27")
		write(w, fileContent)
	}))
	defer server.Close()

	outputDir := t.TempDir()
	fileURL, _ := url.Parse(server.URL + "/files/known-size.zip")

	result := DownloadFile(fileURL, "/files/", outputDir, "test/1.0")

	if result.Error != nil {
		t.Fatalf("DownloadFile returned error: %v", result.Error)
	}
	if result.Size != 27 {
		t.Errorf("result.Size = %d, want 27", result.Size)
	}
}

func TestDownloadFile_WithoutContentLengthOnGET(t *testing.T) {
	// Test the branch where resp.ContentLength <= 0 on GET (totalStr is empty).
	fileContent := "unknown length data"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusOK)
			return
		}
		// Use Flusher to avoid auto Content-Length.
		flusher, ok := w.(http.Flusher)
		if ok {
			write(w, fileContent)
			flusher.Flush()
		} else {
			write(w, fileContent)
		}
	}))
	defer server.Close()

	outputDir := t.TempDir()
	fileURL, _ := url.Parse(server.URL + "/files/nolen.zip")

	result := DownloadFile(fileURL, "/files/", outputDir, "test/1.0")

	if result.Error != nil {
		t.Fatalf("DownloadFile returned error: %v", result.Error)
	}
	if result.Size != int64(len(fileContent)) {
		t.Errorf("result.Size = %d, want %d", result.Size, len(fileContent))
	}
}
