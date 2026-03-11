package config

import "time"

// Config holds all the configuration for the crawler.
type Config struct {
	// URL is the starting URL to crawl.
	URL string
	// OutputDir is the directory where downloaded files will be saved.
	OutputDir string
	// MaxDepth is the maximum recursion depth for crawling.
	MaxDepth int
	// Concurrency is the number of simultaneous downloads.
	Concurrency int
	// UserAgent is the User-Agent header sent with HTTP requests.
	UserAgent string
	// Delay is the time to wait between HTTP requests.
	Delay time.Duration
}

// DownloadableExtensions returns the list of file extensions considered
// as downloadable files.
func DownloadableExtensions() []string {
	return []string{
		".zip",
		".tar.gz",
		".tar.bz2",
		".tar.xz",
		".tgz",
		".rar",
		".7z",
		".pdf",
		".tap",
		".z80",
		".bin",
		".dsk",
	}
}
