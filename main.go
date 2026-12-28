// Bingo Master is a bingo drum for the browser, with shared rooms.
package main

import (
	"context"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gdelgada/golang-bingo-web/internal/config"
	"github.com/gdelgada/golang-bingo-web/internal/rooms"
	"github.com/gdelgada/golang-bingo-web/internal/server"
	"github.com/gdelgada/golang-bingo-web/web"
)

//go:embed VERSION
var versionFile string

// versionSuffix marks the programs built to try a pull request, such as
// "-pr.3.4f94603". It is set when building.
var versionSuffix string

func version() string {
	return strings.TrimSpace(versionFile) + versionSuffix
}

const shutdownTimeout = 8 * time.Second // Docker waits 10 before killing

func main() {
	healthcheck := flag.Bool("healthcheck", false, "check that the server is running and exit")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println(version())
		return
	}

	if err := run(*healthcheck); err != nil {
		log.Fatalf("❌ %v", err)
	}
}

func run(healthcheck bool) error {
	if err := config.LoadDotEnv(); err != nil {
		return err
	}
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	if healthcheck {
		return checkHealth(cfg.Port)
	}

	files := web.Files()
	if cfg.PublicDir != "" {
		if files, err = web.Dir(cfg.PublicDir); err != nil {
			return fmt.Errorf("opening PUBLIC_DIR: %w", err)
		}
	}
	hub := rooms.NewHub(rooms.DefaultLimits)
	handler, err := server.New(cfg, files, hub)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	listener, err := net.Listen("tcp", ":"+strconv.Itoa(cfg.Port))
	if err != nil {
		return err
	}
	greet(cfg, files)

	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       10 * time.Second, // Rooms are not affected
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    16 << 10,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(listener) }()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	stop() // A second Ctrl+C ends the program at once
	log.Print("👋 Closing the rooms")
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	// Shutdown ignores WebSocket connections, which belong to the hub
	return errors.Join(srv.Shutdown(ctx), hub.Shutdown(ctx))
}

func greet(cfg config.Config, files fs.FS) {
	port := strconv.Itoa(cfg.Port)
	log.Printf("🎱 Bingo Master %s", version())
	log.Printf("🌐 On this computer: http://localhost:%s", port)
	if cfg.PublicURL != "" {
		log.Printf("📱 For the players: %s", cfg.PublicURL)
	} else if url := server.LANURL(port); url != "" {
		log.Printf("📱 On other devices of your network: %s", url)
	}
	if cfg.PublicDir != "" {
		log.Printf("📂 Serving files from: %s", cfg.PublicDir)
	}
	if _, err := fs.Stat(files, "index.html"); err != nil {
		log.Print("⚠️  There is no index.html to show")
	}
}

func checkHealth(port int) error {
	client := http.Client{Timeout: 3 * time.Second}
	res, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/", port))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("the server replied %s", res.Status)
	}
	return nil
}
