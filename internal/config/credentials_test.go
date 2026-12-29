package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCredentialStorage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credentials.json")

	expected := Credentials{
		ClientID:     "test-client",
		ClientSecret: "test-secret",
	}

	if err := SaveCredentials(path, expected); err != nil {
		t.Fatal(err)
	}

	actual, err := LoadCredentials(path)
	if err != nil {
		t.Fatal(err)
	}

	if actual != expected {
		t.Fatal("credential round trip failed")
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if info.Mode().Perm() != 0o600 {
		t.Fatal("credential permissions must be 0600")
	}

	expected.ClientSecret = "updated-secret"

	if err := SaveCredentials(path, expected); err != nil {
		t.Fatal(err)
	}

	actual, err = LoadCredentials(path)
	if err != nil || actual != expected {
		t.Fatal("credential replacement failed")
	}

	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadCredentials(path); err == nil {
		t.Fatal("insecure credential file was accepted")
	}
}

func TestCredentialValidation(t *testing.T) {
	for _, credentials := range []Credentials{
		{},
		{ClientID: "test"},
		{ClientSecret: "test"},
		{ClientID: " ", ClientSecret: "test"},
	} {
		if credentials.Validate() == nil {
			t.Fatal("invalid credentials were accepted")
		}
	}
}

func TestCredentialsPath(t *testing.T) {
	actual := CredentialsPath("/data/netatmo-token.json")
	if actual != "/data/netatmo-credentials.json" {
		t.Fatal("unexpected credential path")
	}
}
