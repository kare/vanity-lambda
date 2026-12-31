package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
)

func TestHandleRequest(t *testing.T) {
	tests := map[string]struct {
		path       string
		wantStatus int
	}{
		"plain path":              {path: "/vanity", wantStatus: http.StatusNoContent},
		"line break":              {path: "/new\nline", wantStatus: http.StatusBadRequest},
		"other control character": {path: "/nul\x00byte", wantStatus: http.StatusBadRequest},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			adapter := httpadapter.NewV2(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))
			event := events.APIGatewayV2HTTPRequest{RawPath: tt.path}
			event.RequestContext.DomainName = "kkn.fi"
			event.RequestContext.HTTP.Method = http.MethodGet

			resp, err := handleRequest(adapter)(context.Background(), event)
			if err != nil {
				t.Fatalf("got error %v, want none", err)
			}
			if resp.StatusCode != tt.wantStatus {
				t.Errorf("got status %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}

func TestHandleRequestDoesNotPrintControlCharacters(t *testing.T) {
	tests := map[string]struct {
		rawPath string
		method  string
		path    string
	}{
		"in both paths":           {rawPath: "/new\nline", method: http.MethodGet, path: "/new\nline"},
		"in the path without raw": {rawPath: "", method: http.MethodGet, path: "/new\nline"},
		"in the method":           {rawPath: "/", method: "GE\nT", path: "/"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			adapter := httpadapter.NewV2(http.NotFoundHandler())
			event := events.APIGatewayV2HTTPRequest{RawPath: tt.rawPath}
			event.RequestContext.DomainName = "kkn.fi"
			event.RequestContext.HTTP.Method = tt.method
			event.RequestContext.HTTP.Path = tt.path

			output := captureStdout(t, func() {
				resp, err := handleRequest(adapter)(context.Background(), event)
				if err != nil {
					t.Errorf("got error %v, want none", err)
				}
				if resp.StatusCode != http.StatusBadRequest {
					t.Errorf("got status %d, want %d", resp.StatusCode, http.StatusBadRequest)
				}
			})
			if output != "" {
				t.Errorf("got output %q, want none", output)
			}
		})
	}
}

func captureStdout(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = stdout }()
	f()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(output)
}
