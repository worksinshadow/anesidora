package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/RyannKim327/constellation"
)

// serveStaticFile serves a file from ./static or ./public with a safe basename.
// The ../../ variants let tests run from a subpackage directory.
func serveStaticFile(name, contentType string) constellation.HandlerApi {
	return func(r *constellation.Request, w constellation.Response) {
		clean := filepath.Base(name)
		candidates := []string{
			filepath.Join("static", clean),
			filepath.Join("public", clean),
			filepath.Join("..", "..", "static", clean),
			filepath.Join("..", "..", "public", clean),
		}
		var data []byte
		var err error
		for _, path := range candidates {
			data, err = os.ReadFile(path)
			if err == nil {
				break
			}
		}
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
