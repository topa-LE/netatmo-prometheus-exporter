package web

import (
	"crypto/sha256"
	"crypto/subtle"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"sync"

	_ "embed"

	"github.com/topa-LE/netatmo-prometheus-exporter/internal/config"
)

//go:embed setup.html
var setupHTML string

type setupContext struct {
	CallbackURL string
	CSRFToken   string
	Error       string
	Saved       bool
}

// SetupHandler creates a one-time credential setup interface.
// The caller must expose it only through a protected transport.
func SetupHandler(
	externalURL string,
	password string,
	save func(config.Credentials) error,
) http.Handler {
	page := template.Must(
		template.New("setup").Parse(setupHTML),
	)

	nonce, nonceErr := newOAuthState()

	external, urlErr := url.Parse(externalURL)

	validURL := urlErr == nil &&
		external != nil &&
		external.Host != "" &&
		external.User == nil &&
		external.RawQuery == "" &&
		external.Fragment == "" &&
		(external.Path == "" || external.Path == "/") &&
		(external.Scheme == "http" || external.Scheme == "https")

	callback := strings.TrimRight(externalURL, "/") +
		"/auth/callback"

	expectedPassword := sha256.Sum256([]byte(password))

	var mu sync.Mutex
	completed := false

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set(
			"Content-Security-Policy",
			"default-src 'none'; style-src 'unsafe-inline'; "+
				"form-action 'self'; frame-ancestors 'none'; "+
				"base-uri 'none'",
		)

		if len(password) < 16 || nonceErr != nil ||
			!validURL || save == nil {
			http.Error(w, "Setup is unavailable.", http.StatusServiceUnavailable)
			return
		}

		username, supplied, ok := r.BasicAuth()
		suppliedPassword := sha256.Sum256([]byte(supplied))

		if !ok || username != "setup" ||
			subtle.ConstantTimeCompare(
				suppliedPassword[:],
				expectedPassword[:],
			) != 1 {
			w.Header().Set(
				"WWW-Authenticate",
				`Basic realm="Netatmo Initial Setup", charset="UTF-8"`,
			)
			http.Error(w, "Setup authentication required.", http.StatusUnauthorized)
			return
		}

		if r.URL.Path != "/" && r.URL.Path != "/setup" {
			http.NotFound(w, r)
			return
		}

		mu.Lock()
		defer mu.Unlock()

		render := func(status int, message string) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(status)

			_ = page.Execute(w, setupContext{
				CallbackURL: callback,
				CSRFToken:   nonce,
				Error:       message,
				Saved:       completed,
			})
		}

		switch r.Method {
		case http.MethodGet:
			render(http.StatusOK, "")
			return

		case http.MethodPost:
			if completed {
				render(http.StatusConflict, "Setup has already completed.")
				return
			}

			r.Body = http.MaxBytesReader(w, r.Body, 16384)

			if err := r.ParseForm(); err != nil {
				render(http.StatusBadRequest, "Invalid setup request.")
				return
			}

			if subtle.ConstantTimeCompare(
				[]byte(r.PostForm.Get("csrf_token")),
				[]byte(nonce),
			) != 1 {
				render(http.StatusForbidden, "Invalid setup session.")
				return
			}

			credentials := config.Credentials{
				ClientID: strings.TrimSpace(
					r.PostForm.Get("client_id"),
				),
				ClientSecret: strings.TrimSpace(
					r.PostForm.Get("client_secret"),
				),
			}

			if err := credentials.Validate(); err != nil {
				render(http.StatusBadRequest, "Enter both application credentials.")
				return
			}

			if err := save(credentials); err != nil {
				render(http.StatusInternalServerError, "Unable to save credentials.")
				return
			}

			completed = true
			render(http.StatusOK, "")

		default:
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "Method not allowed.", http.StatusMethodNotAllowed)
		}
	})
}
