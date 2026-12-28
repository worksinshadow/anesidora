package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"anesidora-go/src/app"
	"anesidora-go/src/config"
	"anesidora-go/src/store"
	"anesidora-go/src/telegram"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/db"
	"github.com/RyannKim327/constellation/schema"
)

func TestGuestAccessGuards(t *testing.T) {
	constellation.Endpoints = nil
	a := &app.App{
		DB:      &store.Store{DB: &db.DB{Dialect: schema.Postgres}},
		TG:      telegram.New(config.Config{}),
		Limiter: app.NewLimiter(time.Minute),
	}
	for _, endpoint := range Endpoints(a) {
		constellation.AddEndpoint(endpoint)
	}
	handler := constellation.NewHandler(nil)

	t.Run("upload redirects anonymous visitors to login", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/upload", nil))
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusSeeOther)
		}
		if got := rec.Header().Get("Location"); got != "/login?next=/upload" {
			t.Fatalf("Location = %q, want %q", got, "/login?next=/upload")
		}
	})

	t.Run("login renders for guests and keeps safe next target", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/login?next=/upload", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if !strings.Contains(rec.Body.String(), `name="next"`) || !strings.Contains(rec.Body.String(), `value="/upload"`) {
			t.Fatal("login form did not carry the next field")
		}
	})

	t.Run("unsafe next target is dropped", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/login?next=https://evil.example", nil))
		if strings.Contains(rec.Body.String(), `name="next"`) {
			t.Fatal("external next target should be ignored")
		}
	})
}
