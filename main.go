package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"unicode"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
	"kkn.fi/vanity/v2"
)

func main() {
	domain := os.Getenv("VANITY_DOMAIN")
	if domain == "" {
		log.Fatal("VANITY_DOMAIN must be set, e.g. kkn.fi")
	}
	vcsURL := os.Getenv("VANITY_VCSURL")
	if vcsURL == "" {
		log.Fatal("VANITY_VCSURL must be set, e.g. https://github.com/kare/")
	}

	handler, err := newHandler(domain, vcsURL)
	if err != nil {
		log.Fatalf("failed to init vanity handler: %v", err)
	}
	adapter := httpadapter.NewV2(handler)
	lambda.Start(handleRequest(adapter))
}

func newHandler(domain, vcsURL string) (http.Handler, error) {
	h, err := vanity.NewHandlerWithOptions(vanity.Domain(domain), vanity.VCSURL(vcsURL))
	if err != nil {
		return nil, err
	}
	handler := http.NewServeMux()
	// Redirect the site root to the VCS URL; the vanity handler answers "/" with 404.
	handler.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "" {
			base := strings.TrimRight(vcsURL, "/")
			http.Redirect(w, r, base+r.URL.Path, http.StatusFound)
			return
		}
		h.ServeHTTP(w, r)
	})
	return handler, nil
}

type requestHandler func(context.Context, events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error)

func handleRequest(adapter *httpadapter.HandlerAdapterV2) requestHandler {
	return func(ctx context.Context, event events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
		// The adapter prints the method and the path of a request that it cannot
		// parse, and a line break in them would let the request forge log lines.
		if hasControlCharacter(event) {
			return badRequest(), nil
		}
		if _, err := adapter.EventToRequest(event); err != nil {
			return badRequest(), nil
		}
		return adapter.ProxyWithContext(ctx, event)
	}
}

func hasControlCharacter(event events.APIGatewayV2HTTPRequest) bool {
	request := event.RequestContext.HTTP
	return strings.ContainsFunc(event.RawPath+request.Path+request.Method, unicode.IsControl)
}

func badRequest() events.APIGatewayV2HTTPResponse {
	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusBadRequest,
		Headers:    map[string]string{"Content-Type": "text/plain; charset=utf-8"},
		Body:       http.StatusText(http.StatusBadRequest) + "\n",
	}
}
