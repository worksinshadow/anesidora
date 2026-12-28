package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"anesidora-go/src/app"
	"anesidora-go/src/store"

	"github.com/RyannKim327/constellation"
)

func TestUploadRequiresAuth(t *testing.T) {
	constellation.Endpoints = nil
	a := &app.App{DB: &store.Store{}, Limiter: app.NewLimiter(time.Minute)}
	for _, endpoint := range Endpoints(a) {
		constellation.AddEndpoint(endpoint)
	}
	handler := constellation.NewHandler(nil)

	t.Run("fetch client gets 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/upload", nil)
		req.Header.Set("Accept", "*/*")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["success"] != false {
			t.Fatalf("unexpected response: %s", rec.Body.String())
		}
	})

	t.Run("browser form navigation gets redirected to login", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/upload", nil)
		req.Header.Set("Sec-Fetch-Mode", "navigate")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusSeeOther)
		}
		if got := rec.Header().Get("Location"); got != "/login?next=/upload" {
			t.Fatalf("Location = %q, want %q", got, "/login?next=/upload")
		}
	})
}

func TestAppJSIsServed(t *testing.T) {
	constellation.Endpoints = nil
	a := &app.App{DB: &store.Store{}, Limiter: app.NewLimiter(time.Minute)}
	for _, endpoint := range Endpoints(a) {
		constellation.AddEndpoint(endpoint)
	}
	handler := constellation.NewHandler(nil)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/app.js", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), "total_chunks") {
		t.Fatal("served app.js does not contain chunked upload logic")
	}
}
