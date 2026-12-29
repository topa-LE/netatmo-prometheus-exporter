package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

func serveConfiguredTransport(
	plain func() error,
	secure func(string, string) error,
	listenAddresses ...string,
) error {
	cert := os.Getenv("NETATMO_TLS_CERT_FILE")
	key := os.Getenv("NETATMO_TLS_KEY_FILE")

	if cert == "" && key == "" {
		if os.Getenv("NETATMO_SETUP_PASSWORD") != "" {
			if len(listenAddresses) != 1 {
				return errors.New("administration requires a verified listen address")
			}

			host, _, err := net.SplitHostPort(listenAddresses[0])
			if err != nil || !net.ParseIP(host).IsLoopback() {
				return errors.New("TLS is required for LAN administration")
			}
		}

		return plain()
	}

	if cert == "" || key == "" {
		return errors.New("both TLS certificate and key are required")
	}

	return secure(cert, key)
}

func serveRuntimeHTTP(addr string, handler http.Handler) error {
	if handler == nil {
		handler = http.DefaultServeMux
	}

	password := os.Getenv("NETATMO_SETUP_PASSWORD")

	handler = protectRuntimeHTTP(handler, password)

	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	return serveConfiguredTransport(
		server.ListenAndServe,
		server.ListenAndServeTLS,
		addr,
	)
}

func protectRuntimeHTTP(next http.Handler, password string) http.Handler {
	expected := sha256.Sum256([]byte(password))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" || r.URL.Path == "/version" {
			next.ServeHTTP(w, r)
			return
		}

		w.Header().Set("Cache-Control", "no-store")

		if password == "" {
			http.Error(w, "Administration is not configured", http.StatusForbidden)
			return
		}

		user, supplied, ok := r.BasicAuth()
		actual := sha256.Sum256([]byte(supplied))

		if !ok || user != "setup" ||
			subtle.ConstantTimeCompare(expected[:], actual[:]) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="Netatmo administration"`)
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		if r.URL.Path == "/auth/settoken" ||
			strings.HasPrefix(r.URL.Path, "/debug/") {
			http.NotFound(w, r)
			return
		}

		next.ServeHTTP(w, r)
	})
}
