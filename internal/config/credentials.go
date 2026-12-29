package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Credentials contains the Netatmo application credentials.
type Credentials struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

// Validate checks whether both application credentials are present.
func (c Credentials) Validate() error {
	if strings.TrimSpace(c.ClientID) == "" {
		return errors.New("client ID is required")
	}
	if strings.TrimSpace(c.ClientSecret) == "" {
		return errors.New("client secret is required")
	}
	if len(c.ClientID) > 4096 || len(c.ClientSecret) > 4096 {
		return errors.New("credential length exceeds limit")
	}
	return nil
}

// CredentialsPath returns the credential file beside the token file.
func CredentialsPath(tokenFile string) string {
	return filepath.Join(
		filepath.Dir(tokenFile),
		"netatmo-credentials.json",
	)
}

// LoadCredentials reads a protected local credential file.
func LoadCredentials(path string) (Credentials, error) {
	var credentials Credentials

	info, err := os.Lstat(path)
	if err != nil {
		return credentials, err
	}

	if !info.Mode().IsRegular() {
		return credentials, errors.New("invalid credential file type")
	}

	if info.Mode().Perm()&0o077 != 0 {
		return credentials, errors.New("insecure credential file permissions")
	}

	if info.Size() > 32768 {
		return credentials, errors.New("credential file exceeds size limit")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return credentials, err
	}

	if err := json.Unmarshal(data, &credentials); err != nil {
		return Credentials{}, errors.New("invalid credential file")
	}

	if err := credentials.Validate(); err != nil {
		return Credentials{}, err
	}

	return credentials, nil
}

// SaveCredentials atomically persists application credentials.
func SaveCredentials(path string, credentials Credentials) error {
	if err := credentials.Validate(); err != nil {
		return err
	}

	data, err := json.MarshalIndent(credentials, "", "  ")
	if err != nil {
		return errors.New("unable to encode credentials")
	}

	file, err := os.CreateTemp(
		filepath.Dir(path),
		".netatmo-credentials-*",
	)
	if err != nil {
		return fmt.Errorf("create credential file: %w", err)
	}

	tempPath := file.Name()

	defer os.Remove(tempPath)
	defer file.Close()

	if err := file.Chmod(0o600); err != nil {
		return err
	}

	if _, err := file.Write(append(data, '\n')); err != nil {
		return err
	}

	if err := file.Sync(); err != nil {
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(tempPath, path)
}
