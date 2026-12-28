package server

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// contentTypes avoids mime.TypeByExtension, which depends on the system: with
// a wrong type in the Windows registry, "nosniff" would block the scripts.
var contentTypes = map[string]string{
	".css":   "text/css; charset=utf-8",
	".html":  "text/html; charset=utf-8",
	".ico":   "image/x-icon",
	".jpg":   "image/jpeg",
	".js":    "text/javascript; charset=utf-8",
	".json":  "application/json",
	".md":    "text/plain; charset=utf-8",
	".png":   "image/png",
	".svg":   "image/svg+xml",
	".txt":   "text/plain; charset=utf-8",
	".woff2": "font/woff2",
}

// static serves files. Unlike http.FileServer, it never lists directories.
type static struct {
	files fs.FS
	etags map[string]string
}

func newStatic(files fs.FS) (*static, error) {
	s := &static{files: files, etags: map[string]string{}}
	err := fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		info, err := entry.Info()
		if err != nil || !info.ModTime().IsZero() {
			return err
		}
		// Files included in the program have no date, so browsers need an
		// ETag to know that their copy is still valid
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		s.etags[name] = `"` + hex.EncodeToString(sum[:16]) + `"`
		return nil
	})
	return s, err
}

func (s *static) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" {
		name = "index.html"
	}
	file, err := s.files.Open(name) // Rejects names with ".."
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	content, seekable := file.(io.ReadSeeker)
	if err != nil || !info.Mode().IsRegular() || !seekable {
		http.NotFound(w, r)
		return
	}

	contentType := contentTypes[strings.ToLower(path.Ext(name))]
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-cache") // Store it, but check for changes
	if etag := s.etags[name]; etag != "" {
		w.Header().Set("ETag", etag)
	}
	http.ServeContent(w, r, name, info.ModTime(), content)
}
