package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestConfiguredTransport(t *testing.T) {
	for _, tc := range []struct {
		cert     string
		key      string
		expected string
		fail     bool
	}{
		{"", "", "http", false},
		{"certificate.pem", "key.pem", "https", false},
		{"certificate.pem", "", "", true},
		{"", "key.pem", "", true},
	} {
		t.Setenv("NETATMO_TLS_CERT_FILE", tc.cert)
		t.Setenv("NETATMO_TLS_KEY_FILE", tc.key)

		selected := ""

		err := serveConfiguredTransport(
			func() error {
				selected = "http"
				return nil
			},
			func(cert, key string) error {
				selected = "https"
				return nil
			},
		)

		if (err != nil) != tc.fail || selected != tc.expected {
			t.Fatal("incorrect transport selection")
		}
	}
}

func TestRuntimeHTTPProtection(t *testing.T) {
	handler := protectRuntimeHTTP(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
		"test-password-only",
	)

	for _, tc := range []struct {
		path     string
		password string
		status   int
	}{
		{"/", "", 401},
		{"/auth/authorize", "", 401},
		{"/auth/callback", "", 401},
		{"/auth/authorize", "wrong", 401},
		{"/auth/authorize", "test-password-only", 200},
		{"/auth/callback", "test-password-only", 200},
		{"/auth/settoken", "test-password-only", 404},
		{"/debug/token", "test-password-only", 404},
		{"/metrics", "", 200},
		{"/version", "", 200},
	} {
		request := httptest.NewRequest(http.MethodGet, tc.path, nil)

		if tc.password != "" {
			request.SetBasicAuth("setup", tc.password)
		}

		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)

		if response.Code != tc.status {
			t.Errorf("%s: got %d, want %d",
				tc.path, response.Code, tc.status)
		}
	}
}

func TestLANAdministrationRequiresTLS(t *testing.T) {
	t.Setenv("NETATMO_SETUP_PASSWORD", "test-password-only")
	t.Setenv("NETATMO_TLS_CERT_FILE", "")
	t.Setenv("NETATMO_TLS_KEY_FILE", "")

	for _, tc := range []struct {
		addr string
		fail bool
	}{
		{"127.0.0.1:9210", false},
		{"[::1]:9210", false},
		{"192.168.178.3:9210", true},
		{":9210", true},
		{"0.0.0.0:9210", true},
	} {
		called := false

		err := serveConfiguredTransport(
			func() error {
				called = true
				return nil
			},
			func(string, string) error {
				t.Fatal("unexpected TLS listener")
				return nil
			},
			tc.addr,
		)

		if (err != nil) != tc.fail || called == tc.fail {
			t.Errorf("unexpected transport result for %s", tc.addr)
		}
	}
}

func TestUnconfiguredAdministrationDisabled(t *testing.T) {
	handler := protectRuntimeHTTP(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
		"",
	)

	for _, tc := range []struct {
		path   string
		status int
	}{
		{"/", 403},
		{"/auth/authorize", 403},
		{"/auth/settoken", 403},
		{"/debug/token", 403},
		{"/metrics", 200},
		{"/version", 200},
	} {
		request := httptest.NewRequest(http.MethodGet, tc.path, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)

		if response.Code != tc.status {
			t.Errorf("%s: got %d, want %d",
				tc.path, response.Code, tc.status)
		}
	}
}
