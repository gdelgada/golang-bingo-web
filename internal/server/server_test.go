package server

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdelgada/golang-bingo-web/internal/config"
	"github.com/gdelgada/golang-bingo-web/internal/rooms"
	"github.com/gdelgada/golang-bingo-web/web"
)

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	h, err := New(config.Config{}, web.Files(), rooms.NewHub(rooms.DefaultLimits))
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func get(h http.Handler, method, path string, header ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://localhost:8000/", nil)
	r.URL.Path = path // As received: NewRequest would reject or clean some paths
	for i := 0; i < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestPageHasSecurityHeaders(t *testing.T) {
	w := get(newTestHandler(t), "GET", "/")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Bingo Master") {
		t.Fatalf("status %d, body %q", w.Code, w.Body)
	}
	for name, want := range map[string]string{
		"Content-Type":                "text/html; charset=utf-8",
		"X-Content-Type-Options":      "nosniff",
		"X-Frame-Options":             "DENY",
		"Referrer-Policy":             "no-referrer",
		"Access-Control-Allow-Origin": "",
	} {
		if got := w.Header().Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	csp := w.Header().Get("Content-Security-Policy")
	for _, want := range []string{"default-src 'none'", "script-src 'self';", "frame-ancestors 'none'"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP lacks %q: %s", want, csp)
		}
	}
	if strings.Contains(csp, "http") {
		t.Errorf("CSP allows other sites: %s", csp)
	}
}

func TestEveryFileHasAContentType(t *testing.T) {
	h := newTestHandler(t)
	err := fs.WalkDir(web.Files(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		w := get(h, "GET", "/"+name)
		if w.Code != http.StatusOK || w.Header().Get("Content-Type") == "application/octet-stream" {
			t.Errorf("%s: status %d, type %q", name, w.Code, w.Header().Get("Content-Type"))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUnchangedFilesAreNotSentAgain(t *testing.T) {
	h := newTestHandler(t)
	etag := get(h, "GET", "/").Header().Get("ETag")
	if etag == "" {
		t.Fatal("no ETag")
	}
	if w := get(h, "GET", "/", "If-None-Match", etag); w.Code != http.StatusNotModified || w.Body.Len() != 0 {
		t.Errorf("status %d with %d bytes, want 304 without body", w.Code, w.Body.Len())
	}
	if w := get(h, "GET", "/", "If-None-Match", `"other"`); w.Code != http.StatusOK {
		t.Errorf("status %d for an old copy, want 200", w.Code)
	}
}

func TestMethods(t *testing.T) {
	h := newTestHandler(t)
	if w := get(h, "HEAD", "/"); w.Code != http.StatusOK {
		t.Errorf("HEAD returned %d", w.Code)
	}
	if w := get(h, "POST", "/"); w.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST returned %d", w.Code)
	}
}

func TestPublicDir(t *testing.T) {
	parent := t.TempDir()
	public := filepath.Join(parent, "public")
	if err := os.MkdirAll(filepath.Join(public, "vendor"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"secret.txt":           "secret",
		"public/index.html":    "page",
		"public/vendor/lib.js": "script",
	} {
		if err := os.WriteFile(filepath.Join(parent, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(parent, "secret.txt"), filepath.Join(public, "link.txt")); err != nil {
		t.Logf("not checking links: %v", err) // Windows may not allow them
	}

	files, err := web.Dir(public)
	if err != nil {
		t.Fatal(err)
	}
	h, err := New(config.Config{}, files, rooms.NewHub(rooms.DefaultLimits))
	if err != nil {
		t.Fatal(err)
	}

	if w := get(h, "GET", "/vendor/lib.js"); w.Code != http.StatusOK ||
		w.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
		t.Errorf("script: status %d, type %q", w.Code, w.Header().Get("Content-Type"))
	}
	for _, path := range []string{
		"/missing", "/vendor", "/vendor/", "/link.txt", "//secret.txt",
		"/../secret.txt", "/vendor/../../secret.txt", `/..\secret.txt`, "/./index.html/",
		"/" + filepath.ToSlash(filepath.Join(parent, "secret.txt")),
	} {
		w := get(h, "GET", path)
		if w.Code == http.StatusOK {
			t.Errorf("%s returned %d: %q", path, w.Code, w.Body)
		}
		if strings.Contains(w.Body.String(), "lib.js") {
			t.Errorf("%s lists the directory", path)
		}
	}
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		name      string
		trust     bool
		remote    string
		forwarded []string
		want      string
	}{
		{"direct", false, "192.0.2.1:1234", nil, "192.0.2.1"},
		{"forged header", false, "192.0.2.1:1234", []string{"198.51.100.7"}, "192.0.2.1"},
		{"proxy", true, "10.0.0.1:1234", []string{"198.51.100.7"}, "198.51.100.7"},
		{"proxy with forged entry", true, "10.0.0.1:1234", []string{"1.1.1.1, 198.51.100.7"}, "198.51.100.7"},
		{"proxy with forged header", true, "10.0.0.1:1234", []string{"1.1.1.1", "198.51.100.7"}, "198.51.100.7"},
		{"invalid entry", true, "10.0.0.1:1234", []string{"unknown"}, "10.0.0.1"},
		{"no header", true, "10.0.0.1:1234", nil, "10.0.0.1"},
		{"IPv4 in IPv6", false, "[::ffff:192.0.2.1]:1234", nil, "192.0.2.1"},
		{"IPv6 network", false, "[2001:db8:1:2:3:4:5:6]:1234", nil, "2001:db8:1:2::/64"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/ws", nil)
			r.RemoteAddr = tt.remote
			for _, value := range tt.forwarded {
				r.Header.Add("X-Forwarded-For", value)
			}
			if got := clientIP(tt.trust)(r); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPublicURL(t *testing.T) {
	tests := []struct{ configured, lanIP, host, want string }{
		{"", "192.168.1.5", "localhost:8000", "http://192.168.1.5:8000"},
		{"", "192.168.1.5", "127.0.0.1:8000", "http://192.168.1.5:8000"},
		{"", "192.168.1.5", "[::1]:8000", "http://192.168.1.5:8000"},
		{"", "192.168.1.5", "localhost", "http://192.168.1.5"},
		{"", "192.168.1.5", "192.168.1.5:8000", ""},
		{"", "192.168.1.5", "bingo.example.com", ""},
		{"", "", "localhost:8000", ""},
		{"https://bingo.example.com", "192.168.1.5", "localhost:8000", "https://bingo.example.com"},
	}
	for _, tt := range tests {
		r := httptest.NewRequest("GET", "/ws", nil)
		r.Host = tt.host
		if got := publicURL(tt.configured, tt.lanIP)(r); got != tt.want {
			t.Errorf("publicURL(%q, %q) for %s = %q, want %q", tt.configured, tt.lanIP, tt.host, got, tt.want)
		}
	}
}
