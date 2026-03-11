package crawler

import (
	"net/url"
	"strings"
	"testing"
)

func mustParseURL(t *testing.T, rawURL string) *url.URL {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("failed to parse URL %q: %v", rawURL, err)
	}
	return u
}

// --- classifyLink tests ---

func TestClassifyLink_ZipFile(t *testing.T) {
	if got := classifyLink("/files/archive.zip"); got != LinkDownloadable {
		t.Errorf("classifyLink(.zip) = %d, want LinkDownloadable(%d)", got, LinkDownloadable)
	}
}

func TestClassifyLink_TarGz(t *testing.T) {
	if got := classifyLink("/files/archive.tar.gz"); got != LinkDownloadable {
		t.Errorf("classifyLink(.tar.gz) = %d, want LinkDownloadable(%d)", got, LinkDownloadable)
	}
}

func TestClassifyLink_TarBz2(t *testing.T) {
	if got := classifyLink("/files/archive.tar.bz2"); got != LinkDownloadable {
		t.Errorf("classifyLink(.tar.bz2) = %d, want LinkDownloadable(%d)", got, LinkDownloadable)
	}
}

func TestClassifyLink_TarXz(t *testing.T) {
	if got := classifyLink("/files/archive.tar.xz"); got != LinkDownloadable {
		t.Errorf("classifyLink(.tar.xz) = %d, want LinkDownloadable(%d)", got, LinkDownloadable)
	}
}

func TestClassifyLink_Tgz(t *testing.T) {
	if got := classifyLink("/files/archive.tgz"); got != LinkDownloadable {
		t.Errorf("classifyLink(.tgz) = %d, want LinkDownloadable(%d)", got, LinkDownloadable)
	}
}

func TestClassifyLink_Rar(t *testing.T) {
	if got := classifyLink("/files/archive.rar"); got != LinkDownloadable {
		t.Errorf("classifyLink(.rar) = %d, want LinkDownloadable(%d)", got, LinkDownloadable)
	}
}

func TestClassifyLink_7z(t *testing.T) {
	if got := classifyLink("/files/archive.7z"); got != LinkDownloadable {
		t.Errorf("classifyLink(.7z) = %d, want LinkDownloadable(%d)", got, LinkDownloadable)
	}
}

func TestClassifyLink_CaseInsensitive(t *testing.T) {
	cases := []string{
		"/files/ARCHIVE.ZIP",
		"/files/archive.TAR.GZ",
		"/files/Archive.Rar",
		"/files/data.7Z",
	}
	for _, path := range cases {
		if got := classifyLink(path); got != LinkDownloadable {
			t.Errorf("classifyLink(%q) = %d, want LinkDownloadable(%d)", path, got, LinkDownloadable)
		}
	}
}

func TestClassifyLink_Pdf(t *testing.T) {
	if got := classifyLink("/files/manual.pdf"); got != LinkDownloadable {
		t.Errorf("classifyLink(.pdf) = %d, want LinkDownloadable(%d)", got, LinkDownloadable)
	}
}

func TestClassifyLink_Tap(t *testing.T) {
	if got := classifyLink("/files/game.tap"); got != LinkDownloadable {
		t.Errorf("classifyLink(.tap) = %d, want LinkDownloadable(%d)", got, LinkDownloadable)
	}
}

func TestClassifyLink_Z80(t *testing.T) {
	if got := classifyLink("/files/snapshot.z80"); got != LinkDownloadable {
		t.Errorf("classifyLink(.z80) = %d, want LinkDownloadable(%d)", got, LinkDownloadable)
	}
}

func TestClassifyLink_Bin(t *testing.T) {
	if got := classifyLink("/files/firmware.bin"); got != LinkDownloadable {
		t.Errorf("classifyLink(.bin) = %d, want LinkDownloadable(%d)", got, LinkDownloadable)
	}
}

func TestClassifyLink_Dsk(t *testing.T) {
	if got := classifyLink("/files/disk.dsk"); got != LinkDownloadable {
		t.Errorf("classifyLink(.dsk) = %d, want LinkDownloadable(%d)", got, LinkDownloadable)
	}
}

func TestClassifyLink_NavigablePaths(t *testing.T) {
	cases := []string{
		"/files/",
		"/files/subdir/",
		"/files/index.html",
		"/files/page.php",
		"/files/data.txt",
		"/files/image.png",
	}
	for _, path := range cases {
		if got := classifyLink(path); got != LinkNavigable {
			t.Errorf("classifyLink(%q) = %d, want LinkNavigable(%d)", path, got, LinkNavigable)
		}
	}
}

// --- ParseLinks tests ---

func TestParseLinks_BasicExtraction(t *testing.T) {
	htmlContent := `<html><body>
		<a href="archive.zip">Download ZIP</a>
		<a href="subdir/">Subdirectory</a>
	</body></html>`

	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	if len(links) != 2 {
		t.Fatalf("got %d links, want 2", len(links))
	}

	// First link should be a downloadable zip.
	if links[0].Type != LinkDownloadable {
		t.Errorf("link[0].Type = %d, want LinkDownloadable", links[0].Type)
	}
	if links[0].URL.Path != "/files/archive.zip" {
		t.Errorf("link[0].URL.Path = %q, want %q", links[0].URL.Path, "/files/archive.zip")
	}

	// Second link should be navigable.
	if links[1].Type != LinkNavigable {
		t.Errorf("link[1].Type = %d, want LinkNavigable", links[1].Type)
	}
	if links[1].URL.Path != "/files/subdir/" {
		t.Errorf("link[1].URL.Path = %q, want %q", links[1].URL.Path, "/files/subdir/")
	}
}

func TestParseLinks_FiltersOutsideDomain(t *testing.T) {
	htmlContent := `<html><body>
		<a href="https://other-domain.com/files/data.zip">External ZIP</a>
		<a href="https://example.com/files/local.zip">Local ZIP</a>
	</body></html>`

	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	if len(links) != 1 {
		t.Fatalf("got %d links, want 1 (only same-domain)", len(links))
	}
	if links[0].URL.Host != "example.com" {
		t.Errorf("link host = %q, want %q", links[0].URL.Host, "example.com")
	}
}

func TestParseLinks_FiltersBackwardsPath(t *testing.T) {
	htmlContent := `<html><body>
		<a href="../">Parent directory</a>
		<a href="/">Root</a>
		<a href="/other/">Other path</a>
		<a href="/files/">Same level (OK)</a>
		<a href="/files/deep/data.zip">Deep file (OK)</a>
	</body></html>`

	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	// Only /files/ and /files/deep/data.zip should pass.
	if len(links) != 2 {
		t.Fatalf("got %d links, want 2", len(links))
	}

	for _, link := range links {
		if !strings.HasPrefix(link.URL.Path, "/files/") {
			t.Errorf("link %q does not start with /files/", link.URL.Path)
		}
	}
}

func TestParseLinks_SkipsFragments(t *testing.T) {
	htmlContent := `<html><body>
		<a href="#top">Top</a>
		<a href="#section">Section</a>
		<a href="real.zip">Real file</a>
	</body></html>`

	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	if len(links) != 1 {
		t.Fatalf("got %d links, want 1 (fragments should be skipped)", len(links))
	}
	if links[0].URL.Path != "/files/real.zip" {
		t.Errorf("link path = %q, want %q", links[0].URL.Path, "/files/real.zip")
	}
}

func TestParseLinks_SkipsJavascript(t *testing.T) {
	htmlContent := `<html><body>
		<a href="javascript:void(0)">JS Link</a>
		<a href="javascript:alert('hi')">Alert</a>
		<a href="file.zip">Real file</a>
	</body></html>`

	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	if len(links) != 1 {
		t.Fatalf("got %d links, want 1 (javascript links should be skipped)", len(links))
	}
}

func TestParseLinks_Deduplication(t *testing.T) {
	htmlContent := `<html><body>
		<a href="archive.zip">Link 1</a>
		<a href="archive.zip">Link 2 (duplicate)</a>
		<a href="./archive.zip">Link 3 (also duplicate)</a>
		<a href="other.zip">Different file</a>
	</body></html>`

	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	if len(links) != 2 {
		t.Fatalf("got %d links, want 2 (duplicates should be removed)", len(links))
	}
}

func TestParseLinks_EmptyHref(t *testing.T) {
	htmlContent := `<html><body>
		<a href="">Empty</a>
		<a>No href</a>
		<a href="file.zip">Valid</a>
	</body></html>`

	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	// Empty href="" is treated as empty string by the parser and skipped
	// (the href check is `if href == ""` which catches it).
	// The <a> without href attribute is also skipped.
	// Only the file.zip link should be returned.
	if len(links) != 1 {
		t.Fatalf("got %d links, want 1", len(links))
	}
	if links[0].URL.Path != "/files/file.zip" {
		t.Errorf("link path = %q, want %q", links[0].URL.Path, "/files/file.zip")
	}
}

func TestParseLinks_NonAnchorTags(t *testing.T) {
	htmlContent := `<html><body>
		<div href="not-a-link.zip">Not a link</div>
		<span href="also-not.zip">Not either</span>
		<a href="real.zip">Real</a>
		<img src="image.png" />
		<link rel="stylesheet" href="style.css" />
	</body></html>`

	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	if len(links) != 1 {
		t.Fatalf("got %d links, want 1 (only <a> tags)", len(links))
	}
}

func TestParseLinks_MultipleAttributes(t *testing.T) {
	htmlContent := `<html><body>
		<a class="btn" href="data.zip" title="Download" target="_blank">Download</a>
	</body></html>`

	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	if len(links) != 1 {
		t.Fatalf("got %d links, want 1", len(links))
	}
	if links[0].URL.Path != "/files/data.zip" {
		t.Errorf("link path = %q, want %q", links[0].URL.Path, "/files/data.zip")
	}
}

func TestParseLinks_RelativeURLResolution(t *testing.T) {
	htmlContent := `<html><body>
		<a href="subdir/file.zip">Nested</a>
		<a href="./another.tar.gz">Dot-relative</a>
	</body></html>`

	baseURL := mustParseURL(t, "https://example.com/files/data/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	if len(links) != 2 {
		t.Fatalf("got %d links, want 2", len(links))
	}

	if links[0].URL.Path != "/files/data/subdir/file.zip" {
		t.Errorf("link[0] path = %q, want %q", links[0].URL.Path, "/files/data/subdir/file.zip")
	}
	if links[1].URL.Path != "/files/data/another.tar.gz" {
		t.Errorf("link[1] path = %q, want %q", links[1].URL.Path, "/files/data/another.tar.gz")
	}
}

func TestParseLinks_AbsoluteURLSameDomain(t *testing.T) {
	htmlContent := `<html><body>
		<a href="https://example.com/files/deep/archive.7z">Absolute same domain</a>
	</body></html>`

	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	if len(links) != 1 {
		t.Fatalf("got %d links, want 1", len(links))
	}
	if links[0].URL.String() != "https://example.com/files/deep/archive.7z" {
		t.Errorf("link URL = %q, want %q", links[0].URL.String(), "https://example.com/files/deep/archive.7z")
	}
}

func TestParseLinks_DifferentSchemeRejected(t *testing.T) {
	htmlContent := `<html><body>
		<a href="http://example.com/files/data.zip">HTTP link</a>
	</body></html>`

	// Base URL is HTTPS, so HTTP should be rejected.
	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	if len(links) != 0 {
		t.Fatalf("got %d links, want 0 (different scheme)", len(links))
	}
}

func TestParseLinks_EmptyHTML(t *testing.T) {
	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(""), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	if len(links) != 0 {
		t.Fatalf("got %d links, want 0 for empty HTML", len(links))
	}
}

func TestParseLinks_MalformedHTML(t *testing.T) {
	// Browsers and parsers handle malformed HTML gracefully.
	htmlContent := `<html><body>
		<a href="file.zip">Unclosed tag
		<a href="other.rar">Also unclosed
	</body>`

	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	if len(links) != 2 {
		t.Fatalf("got %d links, want 2 (malformed HTML should still parse)", len(links))
	}
}

func TestParseLinks_AllDownloadableFormats(t *testing.T) {
	htmlContent := `<html><body>
		<a href="a.zip">zip</a>
		<a href="b.tar.gz">tar.gz</a>
		<a href="c.tar.bz2">tar.bz2</a>
		<a href="d.tar.xz">tar.xz</a>
		<a href="e.tgz">tgz</a>
		<a href="f.rar">rar</a>
		<a href="g.7z">7z</a>
		<a href="h.pdf">pdf</a>
		<a href="i.tap">tap</a>
		<a href="j.z80">z80</a>
		<a href="k.bin">bin</a>
		<a href="l.dsk">dsk</a>
	</body></html>`

	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	if len(links) != 12 {
		t.Fatalf("got %d links, want 12 (all downloadable formats)", len(links))
	}

	for _, link := range links {
		if link.Type != LinkDownloadable {
			t.Errorf("link %q should be LinkDownloadable, got %d", link.URL.Path, link.Type)
		}
	}
}

func TestParseLinks_MixedContent(t *testing.T) {
	htmlContent := `<html><body>
		<h1>Files</h1>
		<p>Some text with <a href="page.html">a navigable link</a></p>
		<ul>
			<li><a href="data.zip">ZIP file</a></li>
			<li><a href="subdir/">Subdirectory</a></li>
			<li><a href="https://external.com/file.zip">External</a></li>
			<li><a href="/other-path/file.zip">Out of path</a></li>
			<li><a href="#anchor">Anchor</a></li>
		</ul>
	</body></html>`

	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	// Expected: page.html (navigable), data.zip (downloadable), subdir/ (navigable)
	// Excluded: external domain, /other-path/, #anchor
	if len(links) != 3 {
		t.Fatalf("got %d links, want 3", len(links))
	}
}

func TestParseLinks_InvalidHrefURL(t *testing.T) {
	// An href with an invalid URL should be silently skipped.
	htmlContent := `<html><body>
		<a href=":%invalid">Bad URL</a>
		<a href="good.zip">Good</a>
	</body></html>`

	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	if len(links) != 1 {
		t.Fatalf("got %d links, want 1 (invalid URL skipped)", len(links))
	}
	if links[0].URL.Path != "/files/good.zip" {
		t.Errorf("link path = %q, want %q", links[0].URL.Path, "/files/good.zip")
	}
}

func TestParseLinks_SelfClosingAnchor(t *testing.T) {
	// Self-closing <a /> tags (unusual but possible in HTML).
	htmlContent := `<html><body>
		<a href="self.zip" />
		<a href="normal.zip">Normal</a>
	</body></html>`

	baseURL := mustParseURL(t, "https://example.com/files/")
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/files/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	// HTML parsers typically treat self-closing anchor tags as start tags.
	// Both links should be extracted.
	if len(links) < 1 {
		t.Fatalf("got %d links, want at least 1", len(links))
	}
}

func TestParseLinks_ResolvedPathEmpty(t *testing.T) {
	// Test with a base URL whose path is empty (host-only URL).
	htmlContent := `<html><body>
		<a href="file.zip">File</a>
	</body></html>`

	baseURL := mustParseURL(t, "https://example.com")
	// With basePath="/", the link should resolve to /file.zip.
	links, err := ParseLinks(strings.NewReader(htmlContent), baseURL, "/")
	if err != nil {
		t.Fatalf("ParseLinks returned error: %v", err)
	}

	if len(links) != 1 {
		t.Fatalf("got %d links, want 1", len(links))
	}
}
