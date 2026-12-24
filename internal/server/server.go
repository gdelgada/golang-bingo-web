// Package server puts together the web page and the game rooms.
package server

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/gdelgada/golang-bingo-web/internal/config"
	"github.com/gdelgada/golang-bingo-web/internal/rooms"
)

// 'unsafe-inline' is limited to styles: index.html uses inline style attributes.
var contentSecurityPolicy = strings.Join([]string{
	"default-src 'none'",
	"script-src 'self'",
	"connect-src 'self'", // Game rooms, over WebSocket
	"style-src 'self' 'unsafe-inline'",
	"font-src 'self'",
	"img-src 'self' data:",
	"base-uri 'none'",
	"form-action 'none'",
	"frame-ancestors 'none'",
}, "; ")

// New returns the handler of the whole application.
func New(cfg config.Config, files fs.FS, hub *rooms.Hub) (http.Handler, error) {
	static, err := newStatic(files)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", static)
	mux.Handle("GET /ws", &rooms.Handler{
		Hub:       hub,
		ClientIP:  clientIP(cfg.TrustProxy),
		PublicURL: publicURL(cfg.PublicURL, lanIP()),
	})
	return securityHeaders(mux), nil
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}
