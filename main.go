package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/aws/aws-lambda-go/lambda"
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
	lambda.Start(handleRequest(handler))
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
