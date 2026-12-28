// Package config reads the settings of the server from the environment.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

const defaultPort = 8000

// Config holds the settings of the server.
type Config struct {
	Port int
	// PublicDir replaces the web files included in the program, if set.
	PublicDir string
	// PublicURL is the address players open, without a trailing slash. If it
	// is empty, the server works it out.
	PublicURL string
	// TrustProxy takes the address of each player from X-Forwarded-For.
	TrustProxy bool
}

// LoadDotEnv adds the variables of a .env file, if there is one, to the
// environment. Variables that are already set win.
func LoadDotEnv() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("reading .env: %w", err)
	}
	return nil
}

// FromEnv reads and validates the settings.
func FromEnv() (Config, error) {
	cfg := Config{Port: defaultPort, PublicDir: os.Getenv("PUBLIC_DIR")}

	// Hosting services usually choose the port and pass it as PORT
	for _, name := range []string{"SERVER_PORT", "PORT"} {
		value := os.Getenv(name)
		if value == "" {
			continue
		}
		port, err := strconv.Atoi(value)
		if err != nil || port < 1 || port > 65535 {
			return Config{}, fmt.Errorf("%s must be a port number, not %q", name, value)
		}
		cfg.Port = port
		break
	}

	if value := os.Getenv("PUBLIC_URL"); value != "" {
		u, err := url.Parse(value)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
			u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return Config{}, fmt.Errorf("PUBLIC_URL must look like https://bingo.example.com, not %q", value)
		}
		cfg.PublicURL = strings.TrimRight(value, "/")
	}

	if value := os.Getenv("TRUST_PROXY"); value != "" {
		trust, err := strconv.ParseBool(value)
		if err != nil {
			return Config{}, fmt.Errorf("TRUST_PROXY must be true or false, not %q", value)
		}
		cfg.TrustProxy = trust
	}
	return cfg, nil
}
