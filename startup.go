package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/topa-LE/netatmo-prometheus-exporter/internal/config"
	"github.com/topa-LE/netatmo-prometheus-exporter/internal/web"
)

// resolveCredentials preserves explicitly configured credentials.
func resolveCredentials(cfg *config.Config) (bool, error) {
	id := strings.TrimSpace(cfg.Netatmo.ClientID)
	secret := strings.TrimSpace(cfg.Netatmo.ClientSecret)

	if id != "" || secret != "" {
		credentials := config.Credentials{
			ClientID: id, ClientSecret: secret,
		}
		if err := credentials.Validate(); err != nil {
			return false, err
		}
		return true, nil
	}

	credentials, err := config.LoadCredentials(
		config.CredentialsPath(cfg.TokenFile),
	)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	cfg.Netatmo.ClientID = credentials.ClientID
	cfg.Netatmo.ClientSecret = credentials.ClientSecret
	return true, nil
}

// setupTransportAllowed requires loopback or a protected HTTPS frontend.
func setupTransportAllowed(addr, externalURL string) bool {
	external, err := url.Parse(externalURL)
	if err != nil || external.Host == "" ||
		external.User != nil ||
		external.RawQuery != "" ||
		external.Fragment != "" ||
		(external.Path != "" && external.Path != "/") {
		return false
	}

	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}

	if external.Scheme == "https" {
		return true
	}

	listenIP := net.ParseIP(host)
	externalIP := net.ParseIP(external.Hostname())

	return external.Scheme == "http" &&
		listenIP != nil && listenIP.IsLoopback() &&
		(external.Hostname() == "localhost" ||
			(externalIP != nil && externalIP.IsLoopback()))
}

// prepareCredentials runs the initial setup only when needed.
func prepareCredentials(cfg *config.Config) error {
	ready, err := resolveCredentials(cfg)
	if err != nil || ready {
		return err
	}

	password := os.Getenv("NETATMO_SETUP_PASSWORD")
	if len(password) < 16 {
		return errors.New(
			"initial setup requires NETATMO_SETUP_PASSWORD (minimum 16 characters)",
		)
	}

	if !setupTransportAllowed(cfg.Addr, cfg.ExternalURL) {
		return errors.New(
			"initial setup requires loopback HTTP or a protected HTTPS frontend",
		)
	}

	path := config.CredentialsPath(cfg.TokenFile)
	saved := make(chan config.Credentials, 1)

	handler := web.SetupHandler(
		cfg.ExternalURL,
		password,
		func(credentials config.Credentials) error {
			if _, err := os.Lstat(path); err == nil {
				return errors.New("credentials already exist")
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}

			if err := config.SaveCredentials(path, credentials); err != nil {
				return err
			}

			saved <- credentials
			return nil
		},
	)

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    16384,
	}

	listener, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return fmt.Errorf("start setup listener: %w", err)
	}
	defer listener.Close()

	serverErrors := make(chan error, 1)

	go func() {
		serverErrors <- serveConfiguredTransport(func() error { return server.Serve(listener) }, func(cert, key string) error { return server.ServeTLS(listener, cert, key) }, listener.Addr().String())
	}()

	log.Info("Initial setup is ready")
	log.Infof("Setup URL: %s/setup", strings.TrimRight(cfg.ExternalURL, "/"))

	select {
	case err := <-serverErrors:
		return fmt.Errorf("setup server stopped: %w", err)

	case credentials := <-saved:
		ctx, cancel := context.WithTimeout(
			context.Background(), 35*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			return fmt.Errorf("finish initial setup: %w", err)
		}

		cfg.Netatmo.ClientID = credentials.ClientID
		cfg.Netatmo.ClientSecret = credentials.ClientSecret
		log.Info("Initial setup complete. Starting exporter.")
		return nil
	}
}
