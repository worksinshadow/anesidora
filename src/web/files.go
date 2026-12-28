package web

import (
	"time"

	"anesidora-go/src/app"
	"anesidora-go/src/store"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

func filesPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 180, time.Minute, func(r *constellation.Request) string {
		files, err := a.DB.PublicFiles(24, "created_at")
		if err != nil {
			files = []store.File{}
		}
		grid := []any{}
		if len(files) > 0 {
			for _, f := range files {
				grid = append(grid, giftCard(f))
			}
		} else {
			grid = append(grid, emptyState("The shelf is empty", "Public, unexpired gifts will appear here.", "/upload", "Wrap a gift"))
		}
		body := elements.Section(constellation.WebComponent{Class: "section", Children: []any{
			elements.Div(constellation.WebComponent{Class: "section-head", Children: []any{
				elements.Div(constellation.WebComponent{Children: []any{
					elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "Open gifts"}),
					elements.H1(constellation.WebComponent{Class: "page-title", Text: "Discover"}),
				}}),
				elements.Form(constellation.WebComponent{Class: "search-box", Attributes: attrs("action", "/search", "method", "get"), Children: []any{
					elements.Input(constellation.WebComponent{Class: "field-input", Attributes: attrs("type", "search", "name", "q", "placeholder", "Search gifts…", "aria-label", "Search gifts")}),
					elements.Button(constellation.WebComponent{Class: "btn btn-small btn-primary", Attributes: attrs("type", "submit"), Text: "Search"}),
				}}),
			}}),
			elements.Div(constellation.WebComponent{Class: "gift-grid", Children: grid}),
		}})
		return page(a, r, "Discover · Anesidora", body)
	})
}
