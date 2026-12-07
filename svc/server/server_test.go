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
