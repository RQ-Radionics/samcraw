package config

import (
	"testing"
	"time"
)

func TestDownloadableExtensions(t *testing.T) {
	exts := DownloadableExtensions()

	if len(exts) == 0 {
		t.Fatal("DownloadableExtensions() returned empty slice")
	}

	// All extensions should start with a dot.
	for _, ext := range exts {
		if ext[0] != '.' {
			t.Errorf("extension %q does not start with '.'", ext)
		}
	}

	// Check that the expected extensions are present.
	expected := map[string]bool{
		".zip":     false,
		".tar.gz":  false,
		".tar.bz2": false,
		".tar.xz":  false,
		".tgz":     false,
		".rar":     false,
		".7z":      false,
		".pdf":     false,
		".tap":     false,
		".z80":     false,
		".bin":     false,
		".dsk":     false,
	}

	for _, ext := range exts {
		if _, ok := expected[ext]; ok {
			expected[ext] = true
		} else {
			t.Errorf("unexpected extension %q in DownloadableExtensions()", ext)
		}
	}

	for ext, found := range expected {
		if !found {
			t.Errorf("expected extension %q not found in DownloadableExtensions()", ext)
		}
	}
}

func TestDownloadableExtensionsReturnsNewSlice(t *testing.T) {
	// Verify that each call returns a new slice (not a shared reference).
	a := DownloadableExtensions()
	b := DownloadableExtensions()

	if &a[0] == &b[0] {
		t.Error("DownloadableExtensions() returns the same slice reference on each call")
	}
}

func TestConfigStruct(t *testing.T) {
	// Verify the Config struct can be instantiated with all fields.
	cfg := Config{
		URL:         "https://example.com/files/",
		OutputDir:   "/tmp/downloads",
		MaxDepth:    5,
		Concurrency: 4,
		UserAgent:   "test/1.0",
		Delay:       500 * time.Millisecond,
	}

	if cfg.URL != "https://example.com/files/" {
		t.Errorf("URL = %q, want %q", cfg.URL, "https://example.com/files/")
	}
	if cfg.OutputDir != "/tmp/downloads" {
		t.Errorf("OutputDir = %q, want %q", cfg.OutputDir, "/tmp/downloads")
	}
	if cfg.MaxDepth != 5 {
		t.Errorf("MaxDepth = %d, want %d", cfg.MaxDepth, 5)
	}
	if cfg.Concurrency != 4 {
		t.Errorf("Concurrency = %d, want %d", cfg.Concurrency, 4)
	}
	if cfg.UserAgent != "test/1.0" {
		t.Errorf("UserAgent = %q, want %q", cfg.UserAgent, "test/1.0")
	}
	if cfg.Delay != 500*time.Millisecond {
		t.Errorf("Delay = %v, want %v", cfg.Delay, 500*time.Millisecond)
	}
}

func TestConfigZeroValue(t *testing.T) {
	// Zero-value Config should have empty/zero fields.
	var cfg Config

	if cfg.URL != "" {
		t.Errorf("zero Config.URL = %q, want empty", cfg.URL)
	}
	if cfg.OutputDir != "" {
		t.Errorf("zero Config.OutputDir = %q, want empty", cfg.OutputDir)
	}
	if cfg.MaxDepth != 0 {
		t.Errorf("zero Config.MaxDepth = %d, want 0", cfg.MaxDepth)
	}
	if cfg.Concurrency != 0 {
		t.Errorf("zero Config.Concurrency = %d, want 0", cfg.Concurrency)
	}
	if cfg.UserAgent != "" {
		t.Errorf("zero Config.UserAgent = %q, want empty", cfg.UserAgent)
	}
	if cfg.Delay != 0 {
		t.Errorf("zero Config.Delay = %v, want 0", cfg.Delay)
	}
}
