package web

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"anesidora-go/src/app"
	"anesidora-go/src/store"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

func searchPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 180, time.Minute, func(r *constellation.Request) string {
		query := strings.TrimSpace((*http.Request)(r).URL.Query().Get("q"))
		if query == "" {
			query = strings.TrimSpace(pathValue(r, "query"))
		}
		if decoded, err := url.QueryUnescape(query); err == nil {
			query = decoded
		}
		if len(query) > 100 {
			query = query[:100]
		}
		files := []store.File{}
		if query != "" {
			if found, err := a.DB.SearchFiles(query, 24); err == nil {
				files = found
			}
		}
		grid := []any{}
		if len(files) > 0 {
			for _, f := range files {
				grid = append(grid, giftCard(f))
			}
		} else {
			grid = append(grid, emptyState("Nothing matched", "Try a different word, or wrap a new gift yourself.", "/upload", "Wrap a gift"))
		}
		heading := "Search gifts"
		if query != "" {
			heading = "Results for “" + query + "”"
		}
		body := elements.Section(constellation.WebComponent{Class: "section", Children: []any{
			elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "Find a gift"}),
			elements.H1(constellation.WebComponent{Class: "page-title", Text: heading}),
			elements.Form(constellation.WebComponent{Class: "search-box search-box-standalone", Attributes: attrs("action", "/search", "method", "get"), Children: []any{
				elements.Input(constellation.WebComponent{Class: "field-input", Attributes: attrs("type", "search", "name", "q", "value", query, "placeholder", "Search by title or note…", "aria-label", "Search gifts")}),
				elements.Button(constellation.WebComponent{Class: "btn btn-small btn-primary", Attributes: attrs("type", "submit"), Text: "Search"}),
			}}),
			elements.Div(constellation.WebComponent{Class: "gift-grid", Children: grid}),
		}})
		return page(a, r, "Search · Anesidora", body)
	})
}
