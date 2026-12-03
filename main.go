package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
	"kkn.fi/vanity"
)

func main() {
	domain := os.Getenv("VANITY_DOMAIN")
	vcsURL := os.Getenv("VANITY_VCSURL")
	if vcsURL == "" {
		log.Fatal("VANITY_VCSURL must be set, e.g. https://github.com/kare/")
	}

	opts := []vanity.Option{vanity.VCSURL(vcsURL)}
	if domain != "" {
		opts = append(opts, vanity.Domain(domain))
	}

	h, err := vanity.NewHandlerWithOptions(opts...)
	if err != nil {
		log.Fatalf("failed to init vanity handler: %v", err)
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
	adapter := httpadapter.NewV2(handler)
	lambda.Start(adapter.ProxyWithContext)
}
