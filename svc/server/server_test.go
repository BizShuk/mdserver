package server

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bizshuk/mdserver/svc/site"
)

func TestBodyHTMLInjectedBeforeClosingBody(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "note.md"), []byte("# Note\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	contentSite, err := site.New(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	snippet := `<script src="https://feedback.shuks.dev/widget.js" data-brand="Shuks" data-product="fun" defer></script>`
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	srv, err := New(contentSite, logger, Options{BodyHTML: snippet})
	if err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{"/", "/note"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, snippet+"\n</body>") {
			t.Fatalf("GET %s missing injected BodyHTML before </body>", path)
		}
	}
}

func TestArticleHTMLOnlyOnMatchingPages(t *testing.T) {
	const SNIPPET = `<div id="after-article"></div>`
	dir := t.TempDir()
	for _, name := range []string{"README.md", "INDEX.md", "spot.FD.20260408.md"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("# Page\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	contentSite, err := site.New(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	cases := []struct {
		match, path string
		want        int
	}{
		{"", "/INDEX", 1},
		{"", "/", 0},
		{"", "/missing", 0},
		{"*.[A-Z]*.[0-9]*.md", "/spot.FD.20260408", 1},
		{"*.[A-Z]*.[0-9]*.md", "/INDEX", 0},
		{"*.[A-Z]*.[0-9]*.md", "/", 0},
	}
	for _, tc := range cases {
		srv, err := New(contentSite, logger, Options{ArticleHTML: SNIPPET, ArticleMatch: tc.match})
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if got := strings.Count(rec.Body.String(), SNIPPET); got != tc.want {
			t.Errorf("match %q GET %s: snippet count = %d, want %d", tc.match, tc.path, got, tc.want)
		}
	}

	if _, err := New(contentSite, logger, Options{ArticleMatch: "["}); err == nil {
		t.Error("malformed ArticleMatch was accepted")
	}
}
