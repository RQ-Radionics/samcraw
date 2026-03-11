package crawler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jorgefuertes/samcraw/config"
)

// write is a test helper that writes to an http.ResponseWriter, ignoring the error.
func write(w http.ResponseWriter, data string) {
	_, _ = w.Write([]byte(data))
}

// --- New() tests ---

func TestNew_ValidURL(t *testing.T) {
	cfg := config.Config{
		URL:         "https://example.com/files/",
		OutputDir:   "/tmp/test",
		MaxDepth:    5,
		Concurrency: 2,
		UserAgent:   "test/1.0",
		Delay:       100 * time.Millisecond,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	if c.baseURL.String() != "https://example.com/files/" {
		t.Errorf("baseURL = %q, want %q", c.baseURL.String(), "https://example.com/files/")
	}
	if c.basePath != "/files/" {
		t.Errorf("basePath = %q, want %q", c.basePath, "/files/")
	}
}

func TestNew_URLWithoutScheme(t *testing.T) {
	cfg := config.Config{
		URL: "example.com/files/",
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	if c.baseURL.Scheme != "https" {
		t.Errorf("scheme = %q, want %q", c.baseURL.Scheme, "https")
	}
}

func TestNew_URLWithoutTrailingSlash(t *testing.T) {
	cfg := config.Config{
		URL: "https://example.com/files/page.html",
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	// Should extract the parent directory path.
	if c.basePath != "/files/" {
		t.Errorf("basePath = %q, want %q", c.basePath, "/files/")
	}
}

func TestNew_RootURL(t *testing.T) {
	cfg := config.Config{
		URL: "https://example.com",
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	if c.basePath != "/" {
		t.Errorf("basePath = %q, want %q", c.basePath, "/")
	}
}

func TestNew_URLWithEmptyPath(t *testing.T) {
	cfg := config.Config{
		URL: "https://example.com",
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	if c.basePath != "/" {
		t.Errorf("basePath = %q, want %q", c.basePath, "/")
	}
}

func TestNew_DeepPath(t *testing.T) {
	cfg := config.Config{
		URL: "https://example.com/a/b/c/d/",
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	if c.basePath != "/a/b/c/d/" {
		t.Errorf("basePath = %q, want %q", c.basePath, "/a/b/c/d/")
	}
}

func TestNew_VisitedMapInitialized(t *testing.T) {
	cfg := config.Config{
		URL: "https://example.com/files/",
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	if c.visited == nil {
		t.Error("visited map is nil, should be initialized")
	}
	if len(c.visited) != 0 {
		t.Errorf("visited map has %d entries, want 0", len(c.visited))
	}
}

// --- Integration tests with httptest ---

func TestRun_SinglePageWithFiles(t *testing.T) {
	outputDir := t.TempDir()

	// A simple page with two zip files.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/files/":
			fmt.Fprint(w, `<html><body>
				<a href="data1.zip">Data 1</a>
				<a href="data2.zip">Data 2</a>
			</body></html>`)
		case "/files/data1.zip":
			w.Header().Set("Content-Length", "13")
			write(w, "zip-content-1")
		case "/files/data2.zip":
			w.Header().Set("Content-Length", "13")
			write(w, "zip-content-2")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 2,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	stats := c.Run()

	if stats.FilesDownloaded != 2 {
		t.Errorf("FilesDownloaded = %d, want 2", stats.FilesDownloaded)
	}
	if stats.Errors != 0 {
		t.Errorf("Errors = %d, want 0", stats.Errors)
	}

	// Verify files exist.
	for _, name := range []string{"data1.zip", "data2.zip"} {
		path := filepath.Join(outputDir, name)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %q to exist", path)
		}
	}
}

func TestRun_RecursiveDirectories(t *testing.T) {
	outputDir := t.TempDir()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/files/":
			fmt.Fprint(w, `<html><body>
				<a href="subdir/">Subdirectory</a>
				<a href="root.zip">Root file</a>
			</body></html>`)
		case "/files/subdir/":
			fmt.Fprint(w, `<html><body>
				<a href="nested.zip">Nested file</a>
			</body></html>`)
		case "/files/root.zip":
			write(w, "root-zip-data")
		case "/files/subdir/nested.zip":
			write(w, "nested-zip-data")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 2,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	stats := c.Run()

	if stats.FilesDownloaded != 2 {
		t.Errorf("FilesDownloaded = %d, want 2", stats.FilesDownloaded)
	}

	// Check nested file was placed in correct subdirectory.
	nestedPath := filepath.Join(outputDir, "subdir", "nested.zip")
	if _, err := os.Stat(nestedPath); os.IsNotExist(err) {
		t.Errorf("expected nested file at %q", nestedPath)
	}
}

func TestRun_MaxDepthWarning(t *testing.T) {
	outputDir := t.TempDir()

	// Create a deep chain of directories: /files/ -> /files/d1/ -> /files/d1/d2/ -> ...
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		switch {
		case path == "/files/":
			fmt.Fprint(w, `<html><body><a href="d1/">Depth 1</a></body></html>`)
		case path == "/files/d1/":
			fmt.Fprint(w, `<html><body><a href="d2/">Depth 2</a></body></html>`)
		case path == "/files/d1/d2/":
			fmt.Fprint(w, `<html><body><a href="d3/">Depth 3</a></body></html>`)
		case path == "/files/d1/d2/d3/":
			fmt.Fprint(w, `<html><body><a href="deep.zip">Deep file</a></body></html>`)
		case strings.HasSuffix(path, ".zip"):
			write(w, "zip-content")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    2, // Limit to depth 2, so d3/ won't be explored.
		Concurrency: 1,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	c.Run()

	if !c.maxDepthReached.Load() {
		t.Error("maxDepthReached should be true when depth limit is hit")
	}
}

func TestRun_NeverGoesBackwardsInPath(t *testing.T) {
	outputDir := t.TempDir()
	parentVisited := false

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/files/sub/":
			// Include a link that goes backwards.
			fmt.Fprint(w, `<html><body>
				<a href="../">Parent (should not follow)</a>
				<a href="data.zip">File</a>
			</body></html>`)
		case "/files/":
			parentVisited = true
			fmt.Fprint(w, `<html><body><p>Parent</p></body></html>`)
		case "/files/sub/data.zip":
			write(w, "data")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/sub/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 1,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	c.Run()

	if parentVisited {
		t.Error("crawler navigated backwards to /files/, which should not happen")
	}
}

func TestRun_NeverFollowsExternalDomain(t *testing.T) {
	outputDir := t.TempDir()

	externalServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("crawler made a request to external domain")
		write(w, "external")
	}))
	defer externalServer.Close()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/files/":
			fmt.Fprintf(w, `<html><body>
				<a href="%s/files/external.zip">External</a>
				<a href="local.zip">Local</a>
			</body></html>`, externalServer.URL)
		case "/files/local.zip":
			write(w, "local-data")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 1,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	stats := c.Run()

	if stats.FilesDownloaded != 1 {
		t.Errorf("FilesDownloaded = %d, want 1 (only local)", stats.FilesDownloaded)
	}
}

func TestRun_NoFiles(t *testing.T) {
	outputDir := t.TempDir()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><body>
			<p>No downloadable files here</p>
			<a href="page.html">Just a page</a>
		</body></html>`)
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 1,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	stats := c.Run()

	if stats.FilesDownloaded != 0 {
		t.Errorf("FilesDownloaded = %d, want 0", stats.FilesDownloaded)
	}
}

func TestRun_ServerError(t *testing.T) {
	outputDir := t.TempDir()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 1,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	stats := c.Run()

	if stats.Errors == 0 {
		t.Error("expected errors > 0 for server error")
	}
	if stats.FilesDownloaded != 0 {
		t.Errorf("FilesDownloaded = %d, want 0", stats.FilesDownloaded)
	}
}

func TestRun_DeduplicatesVisitedPages(t *testing.T) {
	outputDir := t.TempDir()
	visitCount := 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/files/":
			visitCount++
			fmt.Fprint(w, `<html><body>
				<a href="sub/">Sub 1</a>
				<a href="sub/">Sub 2 (duplicate)</a>
			</body></html>`)
		case "/files/sub/":
			fmt.Fprint(w, `<html><body>
				<a href="file.zip">File</a>
			</body></html>`)
		case "/files/sub/file.zip":
			write(w, "data")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 1,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	stats := c.Run()

	if visitCount != 1 {
		t.Errorf("root page visited %d times, want 1", visitCount)
	}
	if stats.FilesDownloaded != 1 {
		t.Errorf("FilesDownloaded = %d, want 1", stats.FilesDownloaded)
	}
}

func TestRun_MultipleFormats(t *testing.T) {
	outputDir := t.TempDir()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/files/":
			fmt.Fprint(w, `<html><body>
				<a href="a.zip">ZIP</a>
				<a href="b.tar.gz">TAR.GZ</a>
				<a href="c.rar">RAR</a>
				<a href="d.7z">7Z</a>
				<a href="e.tgz">TGZ</a>
			</body></html>`)
		default:
			// Serve all files with some content.
			if strings.HasPrefix(r.URL.Path, "/files/") {
				write(w, "archive-content")
			} else {
				http.NotFound(w, r)
			}
		}
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 3,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	stats := c.Run()

	if stats.FilesDownloaded != 5 {
		t.Errorf("FilesDownloaded = %d, want 5", stats.FilesDownloaded)
	}

	// Verify all files exist.
	for _, name := range []string{"a.zip", "b.tar.gz", "c.rar", "d.7z", "e.tgz"} {
		path := filepath.Join(outputDir, name)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %q to exist", path)
		}
	}
}

func TestRun_WithDelay(t *testing.T) {
	outputDir := t.TempDir()
	requestTimes := make([]time.Time, 0)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestTimes = append(requestTimes, time.Now())
		switch r.URL.Path {
		case "/files/":
			fmt.Fprint(w, `<html><body>
				<a href="sub/">Sub</a>
			</body></html>`)
		case "/files/sub/":
			fmt.Fprint(w, `<html><body><p>Empty</p></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	delay := 100 * time.Millisecond
	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 1,
		UserAgent:   "test/1.0",
		Delay:       delay,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	c.Run()

	// With concurrency=1 and delay, the second request should come at least
	// `delay` after the first.
	if len(requestTimes) >= 2 {
		diff := requestTimes[1].Sub(requestTimes[0])
		if diff < delay {
			t.Errorf("delay between requests = %v, want >= %v", diff, delay)
		}
	}
}

func TestRun_UserAgentPropagated(t *testing.T) {
	outputDir := t.TempDir()
	var receivedUA string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedUA = r.Header.Get("User-Agent")
		fmt.Fprint(w, `<html><body><p>Empty</p></body></html>`)
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 1,
		UserAgent:   "my-custom-agent/3.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	c.Run()

	if receivedUA != "my-custom-agent/3.0" {
		t.Errorf("User-Agent = %q, want %q", receivedUA, "my-custom-agent/3.0")
	}
}

func TestRun_CircularLinks(t *testing.T) {
	outputDir := t.TempDir()

	// Pages that link to each other in a cycle.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/files/":
			fmt.Fprint(w, `<html><body>
				<a href="a/">Go to A</a>
				<a href="file.zip">File</a>
			</body></html>`)
		case "/files/a/":
			fmt.Fprint(w, `<html><body>
				<a href="b/">Go to B</a>
			</body></html>`)
		case "/files/a/b/":
			// Links back to /files/a/ - should not cause infinite loop.
			fmt.Fprint(w, `<html><body>
				<a href="/files/a/">Back to A (circular)</a>
				<a href="deep.zip">Deep file</a>
			</body></html>`)
		case "/files/file.zip":
			write(w, "root-file")
		case "/files/a/b/deep.zip":
			write(w, "deep-file")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    10,
		Concurrency: 1,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	// This should complete without hanging.
	stats := c.Run()

	if stats.FilesDownloaded != 2 {
		t.Errorf("FilesDownloaded = %d, want 2", stats.FilesDownloaded)
	}
}

func TestRun_HighConcurrency(t *testing.T) {
	outputDir := t.TempDir()

	// Generate a page with many files.
	var links strings.Builder
	links.WriteString("<html><body>")
	for i := 0; i < 20; i++ {
		fmt.Fprintf(&links, `<a href="file%d.zip">File %d</a>`, i, i)
	}
	links.WriteString("</body></html>")
	indexPage := links.String()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/files/" {
			fmt.Fprint(w, indexPage)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/files/file") && strings.HasSuffix(r.URL.Path, ".zip") {
			write(w, "zip-data-for-"+r.URL.Path)
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 10,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	stats := c.Run()

	if stats.FilesDownloaded != 20 {
		t.Errorf("FilesDownloaded = %d, want 20", stats.FilesDownloaded)
	}
}

func TestRun_DownloadErrorCountedInStats(t *testing.T) {
	outputDir := t.TempDir()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/files/":
			fmt.Fprint(w, `<html><body>
				<a href="good.zip">Good</a>
				<a href="bad.zip">Bad</a>
			</body></html>`)
		case "/files/good.zip":
			write(w, "good-data")
		case "/files/bad.zip":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 1,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	stats := c.Run()

	if stats.FilesDownloaded != 1 {
		t.Errorf("FilesDownloaded = %d, want 1", stats.FilesDownloaded)
	}
	if stats.Errors != 1 {
		t.Errorf("Errors = %d, want 1", stats.Errors)
	}
}

func TestRun_BytesDownloadedAccumulated(t *testing.T) {
	outputDir := t.TempDir()

	file1Content := "1234567890"     // 10 bytes
	file2Content := "abcdefghij1234" // 14 bytes

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/files/":
			fmt.Fprint(w, `<html><body>
				<a href="f1.zip">F1</a>
				<a href="f2.zip">F2</a>
			</body></html>`)
		case "/files/f1.zip":
			write(w, file1Content)
		case "/files/f2.zip":
			write(w, file2Content)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 1,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	stats := c.Run()

	expectedBytes := int64(len(file1Content) + len(file2Content))
	if stats.BytesDownloaded != expectedBytes {
		t.Errorf("BytesDownloaded = %d, want %d", stats.BytesDownloaded, expectedBytes)
	}
}

func TestRun_MaxDepthExactBoundary(t *testing.T) {
	outputDir := t.TempDir()

	// depth 0: /files/
	// depth 1: /files/d1/
	// depth 2: /files/d1/d2/ — should be explored when maxDepth=2
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/files/":
			fmt.Fprint(w, `<html><body><a href="d1/">D1</a></body></html>`)
		case "/files/d1/":
			fmt.Fprint(w, `<html><body><a href="d2/">D2</a></body></html>`)
		case "/files/d1/d2/":
			fmt.Fprint(w, `<html><body><a href="file.zip">File</a><a href="d3/">D3</a></body></html>`)
		case "/files/d1/d2/file.zip":
			write(w, "found-it")
		case "/files/d1/d2/d3/":
			fmt.Fprint(w, `<html><body><a href="unreachable.zip">Unreachable</a></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    2,
		Concurrency: 1,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	stats := c.Run()

	// file.zip at depth 2 should be downloaded.
	if stats.FilesDownloaded != 1 {
		t.Errorf("FilesDownloaded = %d, want 1", stats.FilesDownloaded)
	}

	// d3/ at depth 3 should not be explored; maxDepthReached should be true.
	if !c.maxDepthReached.Load() {
		t.Error("maxDepthReached should be true")
	}
}

func TestRun_OnlySameSchemeFollowed(t *testing.T) {
	outputDir := t.TempDir()

	// HTTPS server that references an HTTP link.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/files/":
			// Include links with http:// scheme (different from test server's http).
			// The test server is http, so an https link would be rejected.
			fmt.Fprint(w, `<html><body>
				<a href="https://127.0.0.1:9999/files/bad.zip">Wrong scheme</a>
				<a href="local.zip">Local</a>
			</body></html>`)
		case "/files/local.zip":
			write(w, "local")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 1,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	stats := c.Run()

	if stats.FilesDownloaded != 1 {
		t.Errorf("FilesDownloaded = %d, want 1 (only same-scheme)", stats.FilesDownloaded)
	}
}

func TestNew_InvalidURL(t *testing.T) {
	cfg := config.Config{
		URL: "://invalid",
	}

	_, err := New(cfg)
	if err == nil {
		t.Error("expected error for invalid URL, got nil")
	}
}

func TestRun_SkippedFilesCountedInStats(t *testing.T) {
	// A download that succeeds with Size=0 should count as skipped.
	outputDir := t.TempDir()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/files/":
			fmt.Fprint(w, `<html><body>
				<a href="empty.zip">Empty</a>
			</body></html>`)
		case "/files/empty.zip":
			// HEAD returns Content-Length=0 (or omits it) and GET returns empty body.
			if r.Method == http.MethodHead {
				w.WriteHeader(http.StatusOK)
				return
			}
			// Write nothing - size will be 0.
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 1,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	stats := c.Run()

	// File downloaded with 0 bytes should be counted as skipped.
	if stats.FilesSkipped != 1 {
		t.Errorf("FilesSkipped = %d, want 1", stats.FilesSkipped)
	}
}

func TestRun_DuplicateDownloadLinksDeduped(t *testing.T) {
	outputDir := t.TempDir()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/files/":
			fmt.Fprint(w, `<html><body>
				<a href="sub1/">Sub1</a>
				<a href="sub2/">Sub2</a>
			</body></html>`)
		case "/files/sub1/":
			// Both sub1 and sub2 link to the same file via absolute URL.
			fmt.Fprint(w, `<html><body>
				<a href="/files/shared.zip">Shared from sub1</a>
			</body></html>`)
		case "/files/sub2/":
			fmt.Fprint(w, `<html><body>
				<a href="/files/shared.zip">Shared from sub2</a>
			</body></html>`)
		case "/files/shared.zip":
			write(w, "shared-data")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := config.Config{
		URL:         server.URL + "/files/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 1,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	stats := c.Run()

	// shared.zip should only be downloaded once.
	if stats.FilesDownloaded != 1 {
		t.Errorf("FilesDownloaded = %d, want 1 (deduped across pages)", stats.FilesDownloaded)
	}
}

func TestRun_ConnectionRefused(t *testing.T) {
	outputDir := t.TempDir()

	cfg := config.Config{
		URL:         "http://127.0.0.1:1/files/",
		OutputDir:   outputDir,
		MaxDepth:    5,
		Concurrency: 1,
		UserAgent:   "test/1.0",
		Delay:       0,
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	stats := c.Run()

	if stats.Errors == 0 {
		t.Error("expected errors > 0 for connection refused")
	}
}
