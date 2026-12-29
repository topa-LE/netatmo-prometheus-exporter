package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/exzz/netatmo-api-go"
)

func TestOAuthStateGeneration(t *testing.T) {
	first, err := newOAuthState()
	if err != nil {
		t.Fatalf("generate first state: %v", err)
	}

	second, err := newOAuthState()
	if err != nil {
		t.Fatalf("generate second state: %v", err)
	}

	if len(first) < 40 {
		t.Fatalf("OAuth state unexpectedly short: %d", len(first))
	}

	if first == second {
		t.Fatal("OAuth states must be unique")
	}
}

func TestValidOAuthState(t *testing.T) {
	tests := []struct {
		name        string
		cookieState string
		queryState  string
		want        bool
	}{
		{"matching state", "abc123", "abc123", true},
		{"mismatched state", "abc123", "xyz789", false},
		{"missing cookie", "", "abc123", false},
		{"missing query", "abc123", "", false},
		{"both missing", "", "", false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := validOAuthState(test.cookieState, test.queryState)
			if got != test.want {
				t.Errorf("validOAuthState() = %v, want %v", got, test.want)
			}
		})
	}
}

func newTestOAuthClient() *netatmo.Client {
	return netatmo.NewClient(netatmo.Config{
		ClientID:     "test-client",
		ClientSecret: "test-secret",
	}, nil)
}

func TestAuthorizeHandler(t *testing.T) {
	handler := AuthorizeHandler(
		"https://example.test",
		newTestOAuthClient(),
	)

	req := httptest.NewRequest(http.MethodGet, "/auth/authorize", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
	}

	location, err := url.Parse(rec.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse redirect URL: %v", err)
	}

	query := location.Query()

	if query.Get("client_id") != "test-client" {
		t.Error("unexpected OAuth client ID")
	}
	if query.Get("scope") != "read_station" {
		t.Errorf("scope = %q, want read_station", query.Get("scope"))
	}
	if query.Get("response_type") != "code" {
		t.Errorf("response_type = %q", query.Get("response_type"))
	}
	if query.Get("redirect_uri") != "https://example.test/auth/callback" {
		t.Errorf("unexpected redirect URI: %s", query.Get("redirect_uri"))
	}
	if query.Get("state") == "" {
		t.Error("OAuth state is missing")
	}

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}

	cookie := cookies[0]

	if cookie.Name != oauthStateCookieName {
		t.Errorf("cookie name = %q", cookie.Name)
	}
	if !cookie.HttpOnly {
		t.Error("OAuth state cookie must be HttpOnly")
	}
	if !cookie.Secure {
		t.Error("HTTPS OAuth state cookie must be Secure")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Error("OAuth state cookie must use SameSite=Lax")
	}
	if cookie.Path != "/auth/callback" {
		t.Errorf("cookie path = %q", cookie.Path)
	}
	if cookie.MaxAge != oauthStateMaxAge {
		t.Errorf("cookie max age = %d", cookie.MaxAge)
	}
}

func TestAuthorizeHandlerHTTPCookie(t *testing.T) {
	handler := AuthorizeHandler(
		"http://example.test",
		newTestOAuthClient(),
	)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/auth/authorize", nil)

	handler.ServeHTTP(rec, req)

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}

	if cookies[0].Secure {
		t.Error("HTTP callback cookie must not require Secure")
	}
}

func TestCallbackHandlerRejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name       string
		cookie     string
		query      string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "missing state cookie",
			query:      "state=abc&code=test",
			wantStatus: http.StatusBadRequest,
			wantBody:   "Invalid or expired OAuth state",
		},
		{
			name:       "mismatched state",
			cookie:     "abc",
			query:      "state=xyz&code=test",
			wantStatus: http.StatusBadRequest,
			wantBody:   "Invalid or expired OAuth state",
		},
		{
			name:       "missing query state",
			cookie:     "abc",
			query:      "code=test",
			wantStatus: http.StatusBadRequest,
			wantBody:   "Invalid or expired OAuth state",
		},
		{
			name:       "authorization rejected",
			cookie:     "abc",
			query:      "state=abc&error=access_denied",
			wantStatus: http.StatusBadRequest,
			wantBody:   "Error processing code: user did not accept",
		},
		{
			name:       "missing authorization code",
			cookie:     "abc",
			query:      "state=abc",
			wantStatus: http.StatusBadRequest,
			wantBody:   "Error processing code: authorization code is missing",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			handler := CallbackHandler(
				context.Background(),
				newTestOAuthClient(),
			)

			req := httptest.NewRequest(
				http.MethodGet,
				"/auth/callback?"+tc.query,
				nil,
			)

			if tc.cookie != "" {
				req.AddCookie(&http.Cookie{
					Name:  oauthStateCookieName,
					Value: tc.cookie,
				})
			}

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d: %s",
					rec.Code, tc.wantStatus, rec.Body.String())
			}

			if !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Errorf("response does not contain %q: %s",
					tc.wantBody, rec.Body.String())
			}

			if len(rec.Result().Cookies()) == 0 {
				t.Error("OAuth state cookie was not cleared")
			}
		})
	}
}

func TestSetTokenHandler(t *testing.T) {
	tests := []struct {
		name       string
		token      string
		wantStatus int
	}{
		{
			name:       "empty refresh token",
			token:      "",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "valid refresh token",
			token:      "test-refresh-token",
			wantStatus: http.StatusFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client := newTestOAuthClient()
			handler := SetTokenHandler(context.Background(), client)

			form := url.Values{}
			form.Set("refresh_token", tc.token)

			req := httptest.NewRequest(
				http.MethodPost,
				"/auth/settoken",
				strings.NewReader(form.Encode()),
			)
			req.Header.Set(
				"Content-Type",
				"application/x-www-form-urlencoded",
			)

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d: %s",
					rec.Code, tc.wantStatus, rec.Body.String())
			}

			if tc.wantStatus == http.StatusFound &&
				rec.Header().Get("Location") != "/" {
				t.Errorf("unexpected redirect: %s",
					rec.Header().Get("Location"))
			}
		})
	}
}
