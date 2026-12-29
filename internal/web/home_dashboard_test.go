package web

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestDashboardStates(t *testing.T) {
	for _, tc := range []struct {
		name  string
		token *oauth2.Token
		err   error
		want  string
	}{
		{
			name: "authorized",
			token: &oauth2.Token{
				AccessToken:  "test-access-token",
				RefreshToken: "test-refresh-token",
				Expiry:       time.Now().Add(time.Hour),
			},
			want: "Netatmo account authorized",
		},
		{
			name: "expired",
			token: &oauth2.Token{
				AccessToken:  "test-access-token",
				RefreshToken: "test-refresh-token",
				Expiry:       time.Now().Add(-time.Hour),
			},
			want: "Refresh required",
		},
		{
			name: "not-connected",
			want: "Not connected",
		},
		{
			name: "unavailable",
			err:  errors.New("private-test-error"),
			want: "temporarily unavailable",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := HomeHandler(
				func() (*oauth2.Token, error) {
					return tc.token, tc.err
				},
			)

			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			handler.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("unexpected status: %d", response.Code)
			}

			body := response.Body.String()

			for _, value := range []string{
				tc.want,
				"Netatmo Prometheus Exporter",
				"Version 1.0.0",
				"/metrics",
				"/version",
				"/auth/authorize",
			} {
				if !strings.Contains(body, value) {
					t.Errorf("missing dashboard content: %s", value)
				}
			}

			for _, secret := range []string{
				"private-test-access-token",
				"private-test-refresh-token",
				"private-test-error",
			} {
				if strings.Contains(body, secret) {
					t.Fatal("private information exposed")
				}
			}

			if response.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("dashboard cache protection missing")
			}
		})
	}
}

func TestDashboardRequestRestrictions(t *testing.T) {
	handler := HomeHandler(
		func() (*oauth2.Token, error) {
			return nil, nil
		},
	)

	for _, tc := range []struct {
		method string
		path   string
		status int
	}{
		{http.MethodGet, "/", 200},
		{http.MethodHead, "/", 200},
		{http.MethodPost, "/", 405},
		{http.MethodGet, "/unknown", 404},
	} {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(tc.method, tc.path, nil)

		handler.ServeHTTP(response, request)

		if response.Code != tc.status {
			t.Errorf("%s %s: got %d, want %d",
				tc.method, tc.path, response.Code, tc.status)
		}
	}
}
