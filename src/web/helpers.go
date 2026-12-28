package web

import (
	"net/http"
	"time"

	"anesidora-go/src/app"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

func pathValue(r *constellation.Request, key string) string {
	return (*http.Request)(r).PathValue(key)
}

func throttleWeb(a *app.App, max int, window time.Duration, next constellation.HandlerWeb) constellation.HandlerWeb {
	return func(r *constellation.Request) string {
		if !a.Limiter.Allow("web:"+app.ClientIP((*http.Request)(r)), max, window) {
			return page(a, r, "Slow down", elements.Section(constellation.WebComponent{
				Class: "section-narrow",
				Children: []any{
					elements.Div(constellation.WebComponent{
						Class: "empty-state",
						Children: []any{
							elements.Span(constellation.WebComponent{Class: "empty-mark", Text: "✧"}),
							elements.H3(constellation.WebComponent{Text: "Too many requests"}),
							elements.P(constellation.WebComponent{Text: "Take a breath and try again in a moment."}),
						},
					}),
				},
			}))
		}
		return next(r)
	}
}

// nextField carries a validated "next" redirect through the login/register form.
func nextField(r *constellation.Request) string {
	target := app.SafeRedirect("", (*http.Request)(r).URL.Query().Get("next"))
	if target == "" {
		return ""
	}
	return elements.Input(constellation.WebComponent{Attributes: attrs("type", "hidden", "name", "next", "value", target)})
}

func field(id, label, kind string, inputAttrs map[string]string) string {
	if _, ok := inputAttrs["type"]; !ok {
		inputAttrs["type"] = kind
	}
	return elements.Div(constellation.WebComponent{Class: "field", Children: []any{
		elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", id), Text: label}),
		elements.Input(constellation.WebComponent{Class: "field-input", Attributes: inputAttrs}),
	}})
}

func notFoundPage(a *app.App, r *constellation.Request, title, message string) string {
	return page(a, r, title+" · Anesidora", elements.Section(constellation.WebComponent{Class: "section-narrow", Children: []any{
		elements.Div(constellation.WebComponent{Class: "empty-state", Children: []any{
			elements.Span(constellation.WebComponent{Class: "empty-mark", Attributes: attrs("aria-hidden", "true"), Text: "✧"}),
			elements.H1(constellation.WebComponent{Class: "page-title", Text: title}),
			elements.P(constellation.WebComponent{Text: message}),
			elements.A(constellation.WebComponent{Class: "btn btn-outline", Attributes: attrs("href", "/"), Text: "Back to the shelf"}),
		}}),
	}}))
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
