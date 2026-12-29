package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestAtomicTokenPersistence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "netatmo-token.json")

	for _, refresh := range []string{"test-initial", "test-rotated"} {
		token := &oauth2.Token{
			AccessToken:  "test-access",
			RefreshToken: refresh,
			Expiry:       time.Now().Add(time.Hour),
		}

		if err := saveTokenFile(path, token); err != nil {
			t.Fatal(err)
		}

		loaded, err := loadToken(path)
		if err != nil {
			t.Fatal(err)
		}

		if loaded.RefreshToken != refresh {
			t.Fatal("stored refresh token mismatch")
		}

		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}

		if info.Mode().Perm() != 0600 {
			t.Fatal("token permissions must be 0600")
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatal("unexpected temporary storage files")
	}
}
