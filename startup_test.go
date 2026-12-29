package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/topa-LE/netatmo-prometheus-exporter/internal/config"
)

func TestStartupCredentialResolution(t *testing.T) {
	cfg := config.Config{
		TokenFile: filepath.Join(t.TempDir(), "token.json"),
	}

	ready, err := resolveCredentials(&cfg)
	if ready || err != nil {
		t.Fatal("fresh installation must enter setup")
	}

	path := config.CredentialsPath(cfg.TokenFile)
	credentials := config.Credentials{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
	}

	if err := config.SaveCredentials(path, credentials); err != nil {
		t.Fatal(err)
	}

	ready, err = resolveCredentials(&cfg)
	if !ready || err != nil ||
		cfg.Netatmo.ClientID != credentials.ClientID ||
		cfg.Netatmo.ClientSecret != credentials.ClientSecret {
		t.Fatal("stored credentials were not restored")
	}

	cfg.Netatmo.ClientID = "explicit-id"
	cfg.Netatmo.ClientSecret = "explicit-secret"

	ready, err = resolveCredentials(&cfg)
	if !ready || err != nil ||
		cfg.Netatmo.ClientID != "explicit-id" {
		t.Fatal("explicit credentials must take precedence")
	}

	cfg.Netatmo.ClientSecret = ""

	if _, err := resolveCredentials(&cfg); err == nil {
		t.Fatal("partial explicit credentials were accepted")
	}

	cfg.Netatmo.ClientID = ""

	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := resolveCredentials(&cfg); err == nil {
		t.Fatal("insecure credential storage was accepted")
	}
}

func TestSetupAwareConfiguration(t *testing.T) {
	args := []string{
		"exporter", "--token-file", "token.json",
	}
	getenv := func(string) string { return "" }

	cfg, err := config.ParseStartup(args, getenv)
	if err != nil || cfg.TokenFile != "token.json" {
		t.Fatal("fresh startup configuration rejected")
	}

	if _, err := config.Parse(args, getenv); err == nil {
		t.Fatal("legacy strict configuration was weakened")
	}
}

func TestSetupTransport(t *testing.T) {
	tests := []struct {
		addr     string
		external string
		want     bool
	}{
		{"127.0.0.1:9210", "http://127.0.0.1:9210", true},
		{"127.0.0.1:9210", "http://localhost:9210", true},
		{":9210", "http://192.168.178.3:9210", false},
		{":9210", "https://exporter.example.test", true},
		{":9210", "ftp://exporter.example.test", false},
		{":9210", "https://exporter.example.test/path", false},
	}

	for _, tt := range tests {
		if setupTransportAllowed(tt.addr, tt.external) != tt.want {
			t.Errorf("unexpected transport result: %s", tt.external)
		}
	}
}
