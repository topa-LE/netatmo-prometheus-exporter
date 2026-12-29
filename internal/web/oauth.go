package web

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/exzz/netatmo-api-go"
	"golang.org/x/oauth2"
)

const (
	oauthStateCookieName = "netatmo_oauth_state"
	oauthStateMaxAge     = 300
)

func newOAuthState() (string, error) {
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("generate OAuth state: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(random), nil
}

func validOAuthState(cookieState, queryState string) bool {
	if cookieState == "" || queryState == "" {
		return false
	}

	return subtle.ConstantTimeCompare(
		[]byte(cookieState),
		[]byte(queryState),
	) == 1
}

func AuthorizeHandler(externalURL string, client *netatmo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		state, err := newOAuthState()
		if err != nil {
			http.Error(w, "Unable to initialize OAuth authorization", http.StatusInternalServerError)
			return
		}

		external, err := url.Parse(externalURL)
		secure := err == nil && strings.EqualFold(external.Scheme, "https")

		http.SetCookie(w, &http.Cookie{
			Name:     oauthStateCookieName,
			Value:    state,
			Path:     "/auth/callback",
			MaxAge:   oauthStateMaxAge,
			Expires:  time.Now().Add(oauthStateMaxAge * time.Second),
			HttpOnly: true,
			Secure:   secure,
			SameSite: http.SameSiteLaxMode,
		})

		redirectURL := externalURL + "/auth/callback"
		authURL := client.AuthCodeURL(redirectURL, state)

		http.Redirect(w, r, authURL, http.StatusFound)
	}
}

func CallbackHandler(ctx context.Context, client *netatmo.Client, persist ...func() error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(oauthStateCookieName)
		if err != nil || !validOAuthState(cookie.Value, r.URL.Query().Get("state")) {
			http.SetCookie(w, &http.Cookie{
				Name:     oauthStateCookieName,
				Value:    "",
				Path:     "/auth/callback",
				MaxAge:   -1,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
			})
			http.Error(w, "Invalid or expired OAuth state", http.StatusBadRequest)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     oauthStateCookieName,
			Value:    "",
			Path:     "/auth/callback",
			MaxAge:   -1,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})

		if err := doCallback(ctx, client, r.URL.Query()); err != nil {
			http.Error(w, fmt.Sprintf("Error processing code: %s", err), http.StatusBadRequest)
			return
		}

		for _, save := range persist {
			if err := save(); err != nil {
				http.Error(w, "Unable to persist authentication", http.StatusInternalServerError)
				return
			}
		}

		http.Redirect(w, r, "/", http.StatusFound)
	}
}

func doCallback(ctx context.Context, client *netatmo.Client, query url.Values) error {
	if query.Get("error") != "" {
		return errors.New("user did not accept")
	}

	state := query.Get("state")
	code := query.Get("code")

	if code == "" {
		return errors.New("authorization code is missing")
	}

	return client.Exchange(ctx, code, state)
}

func SetTokenHandler(ctx context.Context, client *netatmo.Client) http.HandlerFunc {
	return func(wr http.ResponseWriter, r *http.Request) {
		refreshToken := r.FormValue("refresh_token")
		if refreshToken == "" {
			http.Error(wr, "The refresh token can not be empty. Please go back.", http.StatusBadRequest)
			return
		}

		token := &oauth2.Token{
			RefreshToken: refreshToken,
		}
		client.InitWithToken(ctx, token)

		http.Redirect(wr, r, "/", http.StatusFound)
	}
}
