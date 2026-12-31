package main

import (
	"context"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

func TestHandleRequestPassesTheRequest(t *testing.T) {
	type contextKey struct{}
	ctx := context.WithValue(context.Background(), contextKey{}, "value")
	event := events.APIGatewayV2HTTPRequest{
		RawPath:        "/vanity/v2",
		RawQueryString: "go-get=1&x=a%20b",
		Headers:        map[string]string{"user-agent": "GoCommand/1 (+https://go.dev/cmd/go)", "accept": "text/html, */*"},
	}
	event.RequestContext.DomainName = "kkn.fi"
	event.RequestContext.HTTP.Method = http.MethodHead

	var got *http.Request
	handler := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r })
	if _, err := handleRequest(handler)(ctx, event); err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	if got.Method != http.MethodHead {
		t.Errorf("got method %q, want %q", got.Method, http.MethodHead)
	}
	if got.Host != "kkn.fi" {
		t.Errorf("got host %q, want %q", got.Host, "kkn.fi")
	}
	if want := "https://kkn.fi/vanity/v2?go-get=1&x=a%20b"; got.URL.String() != want {
		t.Errorf("got URL %q, want %q", got.URL, want)
	}
	if want := "GoCommand/1 (+https://go.dev/cmd/go)"; got.UserAgent() != want {
		t.Errorf("got user agent %q, want %q", got.UserAgent(), want)
	}
	if want := "text/html, */*"; got.Header.Get("Accept") != want {
		t.Errorf("got accept %q, want %q", got.Header.Get("Accept"), want)
	}
	if got.Context().Value(contextKey{}) != "value" {
		t.Error("the request does not have the context of the invocation")
	}
}

func TestHandleRequestPassesThePath(t *testing.T) {
	tests := map[string]struct {
		rawPath string
		want    string
	}{
		"empty":                    {rawPath: "", want: "/"},
		"without a leading slash":  {rawPath: "vanity", want: "/vanity"},
		"with an at sign first":    {rawPath: "@example.com/vanity", want: "/@example.com/vanity"},
		"with two leading slashes": {rawPath: "//example.com/vanity", want: "//example.com/vanity"},
		"with a question mark":     {rawPath: "/vanity?go-get=0", want: "/vanity?go-get=0"},
		"with a number sign":       {rawPath: "/vanity#top", want: "/vanity#top"},
		"with an encoded slash":    {rawPath: "/vanity%2Fv2", want: "/vanity/v2"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			event := events.APIGatewayV2HTTPRequest{RawPath: tt.rawPath, RawQueryString: "go-get=1"}
			event.RequestContext.DomainName = "kkn.fi"
			event.RequestContext.HTTP.Method = http.MethodGet

			var got *http.Request
			handler := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r })
			if _, err := handleRequest(handler)(context.Background(), event); err != nil {
				t.Fatalf("got error %v, want none", err)
			}
			if got == nil {
				t.Fatal("the handler did not get the request")
			}
			if got.Host != "kkn.fi" {
				t.Errorf("got host %q, want %q", got.Host, "kkn.fi")
			}
			if got.URL.Path != tt.want {
				t.Errorf("got path %q, want %q", got.URL.Path, tt.want)
			}
			if got.URL.RawQuery != "go-get=1" {
				t.Errorf("got query %q, want %q", got.URL.RawQuery, "go-get=1")
			}
		})
	}
}

func TestHandleRequestReturnsTheResponse(t *testing.T) {
	tests := map[string]struct {
		handler    http.HandlerFunc
		wantStatus int
		wantHeader string
		wantBody   string
	}{
		"status, header and body": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-Test", "a")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte("not "))
				_, _ = w.Write([]byte("found"))
			},
			wantStatus: http.StatusNotFound,
			wantHeader: "a",
			wantBody:   "not found",
		},
		"body without a status": {
			handler:    func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) },
			wantStatus: http.StatusOK,
			wantBody:   "ok",
		},
		"nothing written": {
			handler:    func(http.ResponseWriter, *http.Request) {},
			wantStatus: http.StatusOK,
		},
		"only the first status counts": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNotFound)
				w.WriteHeader(http.StatusOK)
			},
			wantStatus: http.StatusNotFound,
		},
		"header with several values": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Add("X-Test", "a")
				w.Header().Add("X-Test", "b")
			},
			wantStatus: http.StatusOK,
			wantHeader: "a, b",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			event := events.APIGatewayV2HTTPRequest{RawPath: "/"}
			event.RequestContext.DomainName = "kkn.fi"
			event.RequestContext.HTTP.Method = http.MethodGet

			resp, err := handleRequest(tt.handler)(context.Background(), event)
			if err != nil {
				t.Fatalf("got error %v, want none", err)
			}
			if resp.StatusCode != tt.wantStatus {
				t.Errorf("got status %d, want %d", resp.StatusCode, tt.wantStatus)
			}
			if got := resp.Headers["X-Test"]; got != tt.wantHeader {
				t.Errorf("got header %q, want %q", got, tt.wantHeader)
			}
			if resp.Body != tt.wantBody {
				t.Errorf("got body %q, want %q", resp.Body, tt.wantBody)
			}
		})
	}
}

func TestHandleRequestRejectsControlCharacters(t *testing.T) {
	tests := map[string]string{
		"line break":               "/new\nline",
		"delete":                   "/new\u007fline",
		"first of the C1 controls": "/new\u0080line",
		"next line":                "/new\u0085line",
		"last of the C1 controls":  "/new\u009fline",
	}
	for name, path := range tests {
		t.Run(name, func(t *testing.T) {
			handler := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				t.Error("the handler got the request")
			})
			event := events.APIGatewayV2HTTPRequest{RawPath: path}
			event.RequestContext.DomainName = "kkn.fi"
			event.RequestContext.HTTP.Method = http.MethodGet

			resp, err := handleRequest(handler)(context.Background(), event)
			if err != nil {
				t.Fatalf("got error %v, want none", err)
			}
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("got status %d, want %d", resp.StatusCode, http.StatusBadRequest)
			}
			if got, want := resp.Headers["Content-Type"], "text/plain; charset=utf-8"; got != want {
				t.Errorf("got content type %q, want %q", got, want)
			}
			if got, want := resp.Headers["X-Content-Type-Options"], "nosniff"; got != want {
				t.Errorf("got content type options %q, want %q", got, want)
			}
		})
	}
}
