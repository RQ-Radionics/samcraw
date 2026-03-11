package crawler

import (
	"io"
	"net/url"
	"strings"

	"golang.org/x/net/html"

	"github.com/jorgefuertes/samcraw/config"
)

// LinkType classifies a discovered link.
type LinkType int

const (
	// LinkDownloadable is a link to a compressed archive file.
	LinkDownloadable LinkType = iota
	// LinkNavigable is a link to a page/directory that should be crawled.
	LinkNavigable
	// LinkIgnored is a link that should be skipped.
	LinkIgnored
)

// Link represents a discovered link with its resolved URL and type.
type Link struct {
	URL  *url.URL
	Type LinkType
}

// ParseLinks reads HTML from r, extracts all <a href="..."> links,
// resolves them against baseURL, and classifies them.
// It enforces that links must:
//   - Stay within the same domain (scheme + host) as baseURL.
//   - Have a path that starts with basePath (no going backwards).
func ParseLinks(r io.Reader, baseURL *url.URL, basePath string) ([]Link, error) {
	tokenizer := html.NewTokenizer(r)
	var links []Link
	seen := make(map[string]bool)

	for {
		tt := tokenizer.Next()
		switch tt {
		case html.ErrorToken:
			err := tokenizer.Err()
			if err == io.EOF {
				return links, nil
			}
			return links, err

		case html.StartTagToken, html.SelfClosingTagToken:
			tn, hasAttr := tokenizer.TagName()
			if string(tn) != "a" || !hasAttr {
				continue
			}

			var href string
			for {
				key, val, more := tokenizer.TagAttr()
				if string(key) == "href" {
					href = string(val)
				}
				if !more {
					break
				}
			}

			if href == "" {
				continue
			}

			// Skip fragments and javascript links.
			if strings.HasPrefix(href, "#") || strings.HasPrefix(href, "javascript:") {
				continue
			}

			// Resolve relative URL against the base URL.
			parsed, err := url.Parse(href)
			if err != nil {
				continue
			}
			resolved := baseURL.ResolveReference(parsed)

			// Enforce same domain (scheme + host).
			if resolved.Scheme != baseURL.Scheme || resolved.Host != baseURL.Host {
				continue
			}

			// Normalize the resolved path.
			resolvedPath := resolved.Path
			if resolvedPath == "" {
				resolvedPath = "/"
			}

			// Enforce that the resolved path starts with basePath (no going backwards).
			if !strings.HasPrefix(resolvedPath, basePath) {
				continue
			}

			// Deduplicate.
			key := resolved.String()
			if seen[key] {
				continue
			}
			seen[key] = true

			// Classify the link.
			linkType := classifyLink(resolvedPath)
			links = append(links, Link{
				URL:  resolved,
				Type: linkType,
			})
		}
	}
}

// classifyLink determines if a URL path points to a downloadable archive
// or a navigable page/directory.
func classifyLink(path string) LinkType {
	lower := strings.ToLower(path)
	for _, ext := range config.DownloadableExtensions() {
		if strings.HasSuffix(lower, ext) {
			return LinkDownloadable
		}
	}
	return LinkNavigable
}
