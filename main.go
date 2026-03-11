package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/jorgefuertes/samcraw/config"
	"github.com/jorgefuertes/samcraw/crawler"
)

const version = "1.0.0"

func main() {
	cfg := config.Config{}

	flag.StringVar(&cfg.URL, "url", "", "Starting URL to crawl (required)")
	flag.StringVar(&cfg.OutputDir, "output", "./downloads", "Output directory for downloaded files")
	flag.IntVar(&cfg.MaxDepth, "depth", 10, "Maximum crawl recursion depth")
	flag.IntVar(&cfg.Concurrency, "concurrency", 3, "Number of simultaneous downloads")
	flag.StringVar(&cfg.UserAgent, "user-agent", "samcraw/"+version, "User-Agent header for HTTP requests")
	delay := flag.Duration("delay", 500*time.Millisecond, "Delay between HTTP requests")
	showVersion := flag.Bool("version", false, "Show version and exit")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "samcraw v%s - Crawl and download compressed archives from a website\n\n", version)
		fmt.Fprintf(os.Stderr, "Usage:\n  samcraw -url <URL> [options]\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nSupported file types: .zip, .tar.gz, .tar.bz2, .tar.xz, .tgz, .rar, .7z, .pdf, .tap, .z80, .bin, .dsk\n")
		fmt.Fprintf(os.Stderr, "\nConstraints:\n")
		fmt.Fprintf(os.Stderr, "  - Only follows links within the same domain\n")
		fmt.Fprintf(os.Stderr, "  - Never navigates backwards in the URL path\n")
		fmt.Fprintf(os.Stderr, "  - Skips files that already exist with the same size\n")
	}

	flag.Parse()

	if *showVersion {
		fmt.Printf("samcraw v%s\n", version)
		os.Exit(0)
	}

	if cfg.URL == "" {
		fmt.Fprintln(os.Stderr, "Error: -url is required")
		fmt.Fprintln(os.Stderr)
		flag.Usage()
		os.Exit(1)
	}

	cfg.Delay = *delay

	// Validate concurrency.
	if cfg.Concurrency < 1 {
		fmt.Fprintln(os.Stderr, "Error: -concurrency must be at least 1")
		os.Exit(1)
	}

	// Validate max depth.
	if cfg.MaxDepth < 1 {
		fmt.Fprintln(os.Stderr, "Error: -depth must be at least 1")
		os.Exit(1)
	}

	// Create the output directory if it doesn't exist.
	if err := os.MkdirAll(cfg.OutputDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output directory: %v\n", err)
		os.Exit(1)
	}

	// Create and run the crawler.
	c, err := crawler.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	stats := c.Run()

	// Exit with error code if there were errors and no downloads.
	if stats.Errors > 0 && stats.FilesDownloaded == 0 {
		os.Exit(1)
	}
}
