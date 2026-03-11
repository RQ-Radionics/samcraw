package crawler

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jorgefuertes/samcraw/config"
)

// Stats holds crawl statistics.
type Stats struct {
	FilesDownloaded int64
	FilesSkipped    int64
	Errors          int64
	BytesDownloaded int64
}

// task represents a crawl task: a URL to visit at a given depth.
type task struct {
	url   *url.URL
	depth int
}

// Crawler is the main crawler engine.
type Crawler struct {
	cfg             config.Config
	baseURL         *url.URL
	basePath        string
	visited         map[string]bool
	mu              sync.Mutex
	stats           Stats
	maxDepthReached atomic.Bool
}

// New creates a new Crawler from the given configuration.
func New(cfg config.Config) (*Crawler, error) {
	parsed, err := url.Parse(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL %q: %w", cfg.URL, err)
	}

	if parsed.Scheme == "" {
		parsed.Scheme = "https"
	}

	// Ensure the base path ends with "/" for directory-like URLs.
	basePath := parsed.Path
	if basePath == "" {
		basePath = "/"
	}
	if !strings.HasSuffix(basePath, "/") {
		// If the path looks like a file, use its parent directory.
		basePath = basePath[:strings.LastIndex(basePath, "/")+1]
	}

	return &Crawler{
		cfg:      cfg,
		baseURL:  parsed,
		basePath: basePath,
		visited:  make(map[string]bool),
	}, nil
}

// Run starts the crawling process and blocks until it completes.
func (c *Crawler) Run() Stats {
	fmt.Printf("Starting crawl from: %s\n", c.baseURL.String())
	fmt.Printf("Base path: %s\n", c.basePath)
	fmt.Printf("Output dir: %s\n", c.cfg.OutputDir)
	fmt.Printf("Max depth: %d | Concurrency: %d | Delay: %s\n",
		c.cfg.MaxDepth, c.cfg.Concurrency, c.cfg.Delay)
	fmt.Println(strings.Repeat("-", 60))

	// Channel for crawl tasks and download tasks.
	crawlCh := make(chan task, 1000)
	downloadCh := make(chan *url.URL, 1000)

	// taskWg tracks pending crawl tasks (pages to visit).
	// It is incremented before sending to crawlCh and decremented
	// when crawlPage finishes processing a task.
	var taskWg sync.WaitGroup

	var downloadWg sync.WaitGroup

	// Start download workers.
	for i := 0; i < c.cfg.Concurrency; i++ {
		downloadWg.Add(1)
		go func() {
			defer downloadWg.Done()
			for fileURL := range downloadCh {
				result := DownloadFile(fileURL, c.basePath, c.cfg.OutputDir, c.cfg.UserAgent)
				if result.Error != nil {
					fmt.Printf("  ERR   %s: %v\n", result.URL, result.Error)
					atomic.AddInt64(&c.stats.Errors, 1)
				} else if result.Size > 0 {
					atomic.AddInt64(&c.stats.FilesDownloaded, 1)
					atomic.AddInt64(&c.stats.BytesDownloaded, result.Size)
				} else {
					atomic.AddInt64(&c.stats.FilesSkipped, 1)
				}
			}
		}()
	}

	// Start crawl workers.
	for i := 0; i < c.cfg.Concurrency; i++ {
		go func() {
			for t := range crawlCh {
				c.crawlPage(t, crawlCh, downloadCh, &taskWg)
			}
		}()
	}

	// Seed the initial URL.
	taskWg.Add(1)
	crawlCh <- task{url: c.baseURL, depth: 0}

	// Wait for all crawl tasks to finish, then close channels.
	taskWg.Wait()
	close(crawlCh)
	close(downloadCh)

	// Wait for all downloads to finish.
	downloadWg.Wait()

	// Print summary.
	fmt.Println(strings.Repeat("-", 60))
	if c.maxDepthReached.Load() {
		fmt.Printf("WARNING: Maximum depth (%d) was reached. There may be unexplored content.\n", c.cfg.MaxDepth)
	}
	fmt.Printf("Done. Downloaded: %d | Skipped: %d | Errors: %d | Total size: %s\n",
		c.stats.FilesDownloaded, c.stats.FilesSkipped, c.stats.Errors,
		formatSize(c.stats.BytesDownloaded))

	return c.stats
}

// crawlPage fetches a page, parses its links, and enqueues new tasks.
func (c *Crawler) crawlPage(t task, crawlCh chan<- task, downloadCh chan<- *url.URL, wg *sync.WaitGroup) {
	defer wg.Done()

	// Apply delay.
	if c.cfg.Delay > 0 {
		time.Sleep(c.cfg.Delay)
	}

	pageURL := t.url.String()

	// Mark as visited.
	c.mu.Lock()
	if c.visited[pageURL] {
		c.mu.Unlock()
		return
	}
	c.visited[pageURL] = true
	c.mu.Unlock()

	fmt.Printf("  CRAWL [depth=%d] %s\n", t.depth, pageURL)

	// Fetch the page.
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	req, err := http.NewRequest(http.MethodGet, pageURL, nil)
	if err != nil {
		fmt.Printf("  ERR   %s: %v\n", pageURL, err)
		atomic.AddInt64(&c.stats.Errors, 1)
		return
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("  ERR   %s: %v\n", pageURL, err)
		atomic.AddInt64(&c.stats.Errors, 1)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("  ERR   %s: HTTP %d\n", pageURL, resp.StatusCode)
		atomic.AddInt64(&c.stats.Errors, 1)
		return
	}

	// Parse links from the HTML.
	links, err := ParseLinks(resp.Body, t.url, c.basePath)
	if err != nil {
		fmt.Printf("  ERR   parsing %s: %v\n", pageURL, err)
		atomic.AddInt64(&c.stats.Errors, 1)
		return
	}

	for _, link := range links {
		linkStr := link.URL.String()

		switch link.Type {
		case LinkDownloadable:
			// Check if already visited/enqueued.
			c.mu.Lock()
			if c.visited[linkStr] {
				c.mu.Unlock()
				continue
			}
			c.visited[linkStr] = true
			c.mu.Unlock()

			downloadCh <- link.URL

		case LinkNavigable:
			// Check depth limit.
			if t.depth+1 > c.cfg.MaxDepth {
				c.maxDepthReached.Store(true)
				continue
			}

			// Check if already visited.
			c.mu.Lock()
			if c.visited[linkStr] {
				c.mu.Unlock()
				continue
			}
			c.mu.Unlock()

			wg.Add(1)
			crawlCh <- task{url: link.URL, depth: t.depth + 1}
		}
	}
}
