package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/topa-LE/netatmo-prometheus-exporter/internal/config"
)

func TestSetupWizard(t *testing.T) {
	const password = "test-setup-password-123"

	var saved config.Credentials
	saves := 0

	handler := SetupHandler(
		"https://exporter.example.test",
		password,
		func(credentials config.Credentials) error {
			saved = credentials
			saves++
			return nil
		},
	)

	request := func(method string, form url.Values, auth bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest(
			method,
			"/setup",
			strings.NewReader(form.Encode()),
		)

		if auth {
			req.SetBasicAuth("setup", password)
		}

		req.Header.Set(
			"Content-Type",
			"application/x-www-form-urlencoded",
		)

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	if rec := request(http.MethodGet, nil, false); rec.Code != 401 {
		t.Fatal("unauthenticated setup request was accepted")
	}

	rec := request(http.MethodGet, nil, true)

	if rec.Code != 200 {
		t.Fatalf("setup page returned %d", rec.Code)
	}

	if !strings.Contains(
		rec.Body.String(),
		"https://exporter.example.test/auth/callback",
	) {
		t.Fatal("callback URL missing")
	}

	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("missing cache protection")
	}

	match := regexp.MustCompile(
		`name="csrf_token" value="([^"]+)"`,
	).FindStringSubmatch(rec.Body.String())

	if len(match) != 2 {
		t.Fatal("CSRF token missing")
	}

	form := url.Values{
		"client_id":     {"test-client"},
		"client_secret": {"test-secret"},
		"csrf_token":    {"invalid"},
	}

	if rec := request(http.MethodPost, form, false); rec.Code != 401 {
		t.Fatal("unauthenticated submission was accepted")
	}

	if rec := request(http.MethodPost, form, true); rec.Code != 403 {
		t.Fatal("invalid CSRF token was accepted")
	}

	if saves != 0 {
		t.Fatal("unauthorized credentials were saved")
	}

	form.Set("csrf_token", match[1])
	form.Set("client_secret", "")

	if rec := request(http.MethodPost, form, true); rec.Code != 400 {
		t.Fatal("empty client secret was accepted")
	}

	form.Set("client_secret", "test-secret")

	rec = request(http.MethodPost, form, true)

	if rec.Code != 200 || saves != 1 {
		t.Fatal("valid setup submission failed")
	}

	if saved.ClientID != "test-client" ||
		saved.ClientSecret != "test-secret" {
		t.Fatal("saved credentials do not match")
	}

	if strings.Contains(rec.Body.String(), "test-secret") {
		t.Fatal("secret leaked into HTTP response")
	}

	if rec := request(http.MethodPost, form, true); rec.Code != 409 {
		t.Fatal("completed setup accepted another submission")
	}

	if saves != 1 {
		t.Fatal("credentials were unexpectedly overwritten")
	}
}

func TestSetupDisabledWithoutPassword(t *testing.T) {
	handler := SetupHandler(
		"https://exporter.example.test",
		"",
		func(config.Credentials) error {
			t.Fatal("disabled setup attempted to save")
			return nil
		},
	)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(
		rec,
		httptest.NewRequest(http.MethodGet, "/", nil),
	)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatal("unprotected setup was enabled")
	}
}
