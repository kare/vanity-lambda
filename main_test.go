package main

import (
	"context"
	"net/http"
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
