package main

import (
	"context"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

func TestHandler(t *testing.T) {
	const goImport = `<meta name="go-import" content="kkn.fi/vanity git https://github.com/kare/vanity">`
	tests := map[string]struct {
		method       string
		path         string
		query        string
		wantStatus   int
		wantLocation string
		wantAllow    string
		wantBody     string
	}{
		"root redirects to the VCS URL": {
			method:       http.MethodGet,
			path:         "/",
			wantStatus:   http.StatusFound,
			wantLocation: "https://github.com/kare/",
		},
		"go tool gets the go-import tag": {
			method:     http.MethodGet,
			path:       "/vanity",
			query:      "go-get=1",
			wantStatus: http.StatusOK,
			wantBody:   goImport,
		},
		"go tool gets the repository root for a subpackage": {
			method:     http.MethodGet,
			path:       "/vanity/v2/sub",
			query:      "go-get=1",
			wantStatus: http.StatusOK,
			wantBody:   goImport,
		},
		"browser is redirected to the documentation": {
			method:       http.MethodGet,
			path:         "/vanity",
			wantStatus:   http.StatusTemporaryRedirect,
			wantLocation: "https://pkg.go.dev/kkn.fi/vanity",
		},
		"other methods are not allowed": {
			method:     http.MethodPost,
			path:       "/vanity",
			wantStatus: http.StatusMethodNotAllowed,
			wantAllow:  "GET, HEAD",
		},
		"method in lower case is not allowed": {
			method:     "get",
			path:       "/vanity",
			wantStatus: http.StatusMethodNotAllowed,
			wantAllow:  "GET, HEAD",
		},
	}
	handler, err := newHandler("kkn.fi", "https://github.com/kare")
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}
	handle := handleRequest(handler)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			event := events.APIGatewayV2HTTPRequest{RawPath: tt.path, RawQueryString: tt.query}
			event.RequestContext.DomainName = "kkn.fi"
			event.RequestContext.HTTP.Method = tt.method

			resp, err := handle(context.Background(), event)
			if err != nil {
				t.Fatalf("got error %v, want none", err)
			}
			if resp.StatusCode != tt.wantStatus {
				t.Errorf("got status %d, want %d", resp.StatusCode, tt.wantStatus)
			}
			if got := resp.Headers["Location"]; got != tt.wantLocation {
				t.Errorf("got location %q, want %q", got, tt.wantLocation)
			}
			if got := resp.Headers["Allow"]; got != tt.wantAllow {
				t.Errorf("got allow %q, want %q", got, tt.wantAllow)
			}
			if tt.wantBody == goImport && resp.Headers["Content-Type"] != "text/html; charset=utf-8" {
				t.Errorf("got content type %q, want HTML", resp.Headers["Content-Type"])
			}
			if tt.wantBody != "" && resp.Body != tt.wantBody {
				t.Errorf("got body %q, want %q", resp.Body, tt.wantBody)
			}
		})
	}
}

func TestNewHandlerInvalidDomain(t *testing.T) {
	if _, err := newHandler("https://kkn.fi", "https://github.com/kare"); err == nil {
		t.Error("got no error for a domain with a scheme")
	}
}
