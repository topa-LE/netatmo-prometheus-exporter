package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/oauth2"
)

func saveTokenFile(fileName string, token *oauth2.Token) error {
	if token == nil {
		return fmt.Errorf("cannot persist a nil token")
	}

	data, err := json.Marshal(token)
	if err != nil {
		return err
	}

	dir := filepath.Dir(fileName)

	file, err := os.CreateTemp(dir, ".netatmo-token-*")
	if err != nil {
		return err
	}

	name := file.Name()
	defer os.Remove(name)
	defer file.Close()

	if err := file.Chmod(0600); err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, fileName); err != nil {
		return err
	}

	directory, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer directory.Close()

	return directory.Sync()
}
