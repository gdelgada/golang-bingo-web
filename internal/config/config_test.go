package config

import (
	"os"
	"testing"
)

func setEnv(t *testing.T, env map[string]string) {
	for _, name := range []string{"SERVER_PORT", "PORT", "PUBLIC_DIR", "PUBLIC_URL", "TRUST_PROXY"} {
		t.Setenv(name, env[name])
	}
}

func TestFromEnv(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want Config
	}{
		{"defaults", nil, Config{Port: 8000}},
		{"hosting port", map[string]string{"PORT": "10000"}, Config{Port: 10000}},
		{"own port wins", map[string]string{"PORT": "10000", "SERVER_PORT": "3000"}, Config{Port: 3000}},
		{
			"everything",
			map[string]string{"PUBLIC_DIR": "web", "PUBLIC_URL": "https://bingo.example.com/", "TRUST_PROXY": "true"},
			Config{Port: 8000, PublicDir: "web", PublicURL: "https://bingo.example.com", TrustProxy: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.env)
			got, err := FromEnv()
			if err != nil || got != tt.want {
				t.Errorf("FromEnv() = %+v, %v; want %+v", got, err, tt.want)
			}
		})
	}
}

func TestFromEnvRejectsInvalidValues(t *testing.T) {
	for _, tt := range [][2]string{
		{"SERVER_PORT", "abc"},
		{"SERVER_PORT", "0"},
		{"PORT", "65536"},
		{"PUBLIC_URL", "bingo.example.com"},
		{"PUBLIC_URL", "javascript:alert(1)"},
		{"PUBLIC_URL", "https://bingo.example.com/#room"},
		{"TRUST_PROXY", "maybe"},
	} {
		setEnv(t, map[string]string{tt[0]: tt[1]})
		if _, err := FromEnv(); err == nil {
			t.Errorf("%s=%s was accepted", tt[0], tt[1])
		}
	}
}

func TestLoadDotEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	setEnv(t, nil)
	if err := LoadDotEnv(); err != nil {
		t.Errorf("without a file: %v", err)
	}

	os.Unsetenv("PUBLIC_DIR") // Restored by setEnv
	t.Setenv("SERVER_PORT", "3000")
	if err := os.WriteFile(".env", []byte("SERVER_PORT=4000\nPUBLIC_DIR=files\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := LoadDotEnv(); err != nil {
		t.Fatal(err)
	}
	cfg, err := FromEnv()
	if err != nil || cfg.Port != 3000 || cfg.PublicDir != "files" {
		t.Errorf("FromEnv() = %+v, %v", cfg, err)
	}
}
