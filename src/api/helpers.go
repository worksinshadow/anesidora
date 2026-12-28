package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"anesidora-go/src/app"
	"anesidora-go/src/store"

	"github.com/RyannKim327/constellation"
)

type fileJSON struct {
	store.PublicFile
	User *store.UserInfo `json:"user,omitempty"`
}

func writeJSON(w constellation.Response, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w constellation.Response, status int, message string) {
	writeJSON(w, status, map[string]any{"success": false, "error": message})
}

func throttle(a *app.App, max int, window time.Duration, next constellation.HandlerApi) constellation.HandlerApi {
	return func(r *constellation.Request, w constellation.Response) {
		if !a.Limiter.Allow("api:"+app.ClientIP((*http.Request)(r)), max, window) {
			writeError(w, http.StatusTooManyRequests, "too many requests, please slow down")
			return
		}
		next(r, w)
	}
}

func wantsJSON(r *constellation.Request) bool {
	if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		return true
	}
	accept := r.Header.Get("Accept")
	return strings.Contains(accept, "application/json") && !strings.Contains(accept, "text/html")
}

func pathValue(r *constellation.Request, key string) string {
	return (*http.Request)(r).PathValue(key)
}

func decodeJSON(r *constellation.Request) (map[string]any, error) {
	var payload map[string]any
	err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(&payload)
	return payload, err
}

func decodeFormOrJSON(r *constellation.Request) (map[string]any, error) {
	if wantsJSON(r) {
		return decodeJSON(r)
	}
	if err := (*http.Request)(r).ParseForm(); err != nil {
		return nil, err
	}
	out := make(map[string]any)
	for key, values := range (*http.Request)(r).Form {
		if len(values) > 0 {
			out[key] = values[0]
		}
	}
	return out, nil
}

func asString(value any) string {
	s, _ := value.(string)
	return strings.TrimSpace(s)
}

func asInt(value any) int {
	switch v := value.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	case string:
		var n int
		_, _ = fmt.Sscanf(v, "%d", &n)
		return n
	default:
		return 0
	}
}

func decorate(a *app.App, files []store.File) []fileJSON {
	out := make([]fileJSON, 0, len(files))
	users := make(map[int64]store.UserInfo)
	for _, f := range files {
		item := fileJSON{PublicFile: f.Public()}
		if f.UserID != nil {
			info, ok := users[*f.UserID]
			if !ok {
				if user, err := a.DB.UserByID(*f.UserID); err == nil {
					info = user.Info()
				}
				users[*f.UserID] = info
			}
			if info.ID != 0 {
				item.User = &info
			}
		}
		out = append(out, item)
	}
	return out
}

func redirectTarget(r *constellation.Request, payload map[string]any, fallback string) string {
	return app.SafeRedirect(fallback, asString(payload["next"]), (*http.Request)(r).URL.Query().Get("next"))
}

func redirectOrJSON(r *constellation.Request, w constellation.Response, target string, payload map[string]any) {
	if wantsJSON(r) {
		writeJSON(w, http.StatusCreated, payload)
		return
	}
	http.Redirect(w, (*http.Request)(r), target, http.StatusSeeOther)
}
