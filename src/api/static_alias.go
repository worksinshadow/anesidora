package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/RyannKim327/constellation"
)

// serveStaticFile serves a file from ./static with a safe basename.
func serveStaticFile(name, contentType string) constellation.HandlerApi {
	return func(r *constellation.Request, w constellation.Response) {
		clean := filepath.Base(name)
		data, err := os.ReadFile(filepath.Join("static", clean))
		if err != nil {
			http.NotFound(w, (*http.Request)(r))
			return
		}
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		if strings.HasSuffix(clean, ".svg") {
			w.Header().Set("Content-Type", "image/svg+xml")
		}
		w.Write(data)
	}
}
