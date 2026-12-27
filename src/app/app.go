package app

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"anesidora-go/src/config"
	"anesidora-go/src/store"
	"anesidora-go/src/telegram"
)

// App carries the shared dependencies used by both web and API handlers.
type App struct {
	Cfg     config.Config
	DB      *store.Store
	TG      *telegram.Client
	Limiter *Limiter
}

func New() (*App, error) {
	cfg := config.Load()
	database, err := store.Open(cfg.Database)
	if err != nil {
		return nil, err
	}
	return &App{
		Cfg:     cfg,
		DB:      database,
		TG:      telegram.New(cfg),
		Limiter: NewLimiter(10 * time.Minute),
	}, nil
}

// Limiter is a small in-memory sliding-window throttle per client IP.
type Limiter struct {
	mu      sync.Mutex
	entries map[string][]time.Time
	cleanup time.Duration
}

func NewLimiter(cleanup time.Duration) *Limiter {
	return &Limiter{
		entries: make(map[string][]time.Time),
		cleanup: cleanup,
	}
}

// Allow reports whether a request identified by key is within the given rate.
func (l *Limiter) Allow(key string, max int, window time.Duration) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	for k, times := range l.entries {
		if len(times) == 0 || now.Sub(times[len(times)-1]) > l.cleanup {
			delete(l.entries, k)
		}
	}

	times := l.entries[key]
	kept := times[:0]
	for _, t := range times {
		if now.Sub(t) < window {
			kept = append(kept, t)
		}
	}
	if len(kept) >= max {
		l.entries[key] = kept
		return false
	}
	l.entries[key] = append(kept, now)
	return true
}

// ClientIP extracts the client's address for throttling.
func ClientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		first := strings.TrimSpace(strings.Split(forwarded, ",")[0])
		if net.ParseIP(first) != nil {
			return first
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

