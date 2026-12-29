package web

import (
	_ "embed"
	"html/template"
	"net/http"

	"golang.org/x/oauth2"
)

//go:embed home.html
var homeTemplate string

type dashboardContext struct {
	Valid           bool
	HasRefreshToken bool
	Expiry          string
	Unavailable     bool
}

func HomeHandler(tokenFunc func() (*oauth2.Token, error)) http.HandlerFunc {
	page := template.Must(
		template.New("dashboard").Parse(homeTemplate),
	)

	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set(
			"Content-Security-Policy",
			"default-src 'none'; style-src 'unsafe-inline'; "+
				"frame-ancestors 'none'; base-uri 'none'; "+
				"form-action 'self'",
		)

		status := dashboardContext{
			Expiry: "Not available",
		}

		token, err := tokenFunc()

		if err != nil {
			status.Unavailable = true
		} else if token != nil {
			status.Valid = token.Valid()
			status.HasRefreshToken = token.RefreshToken != ""

			if !token.Expiry.IsZero() {
				status.Expiry = token.Expiry.Local().Format(
					"02 Jan 2006 - 15:04 MST",
				)
			}
		}

		if err := page.Execute(w, status); err != nil {
			return
		}
	}
}
