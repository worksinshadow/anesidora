package web

import (
	"time"

	"anesidora-go/src/app"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

func aboutPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 180, time.Minute, func(r *constellation.Request) string {
		body := elements.Section(constellation.WebComponent{Class: "section-narrow", Children: []any{
			elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "The idea"}),
			elements.H1(constellation.WebComponent{Class: "page-title", Text: "Sharing, with a little more care."}),
			elements.P(constellation.WebComponent{Class: "page-lead", Text: "Anesidora was named after the Greek giver of gifts. This Go edition keeps the heart of the original: a file is never just a download link, it is something wrapped, named, and entrusted to someone else."}),
			elements.Div(constellation.WebComponent{Class: "profile-rule"}),
			elements.Div(constellation.WebComponent{Class: "about-grid", Children: []any{
				aboutCard("01 · Presentation", "Warm paper, pine ink", "Instead of a neon night sky, this edition uses a warm archival palette — parchment surfaces, deep pine ink, a brass accent, and wax-seal stamps — so a gift feels handled rather than broadcast."),
				aboutCard("02 · Storage", "Telegram as the vault", "File bytes are sent to a Telegram chat via the Bot API and referenced by their file_id. The database keeps only metadata. Downloads stream through this server, so the bot token is never handed to visitors."),
				aboutCard("03 · Privacy", "Sealed and temporary", "Optional passwords are stored as salted PBKDF2-SHA256 hashes. Expired and protected gifts are excluded from public listings and search. Accounts use server-side sessions with HttpOnly cookies."),
			}}),
			elements.Div(constellation.WebComponent{Class: "paper-card about-callout", Children: []any{
				elements.Span(constellation.WebComponent{Class: "stamp stamp-open", Text: "Built with Constellation"}),
				elements.P(constellation.WebComponent{Text: "Go standard library HTTP routing, PostgreSQL metadata via Constellation's DB package, plain CSS with Tailwind v4 tokens, and the Telegram Bot API."}),
				elements.A(constellation.WebComponent{Class: "btn btn-primary", Attributes: attrs("href", "/upload"), Text: "Wrap a gift now"}),
			}}),
		}})
		return page(a, r, "About · Anesidora", body)
	})
}

func aboutCard(eyebrow, title, text string) string {
	return elements.Div(constellation.WebComponent{Class: "paper-card about-card", Children: []any{
		elements.Span(constellation.WebComponent{Class: "eyebrow", Text: eyebrow}),
		elements.H2(constellation.WebComponent{Text: title}),
		elements.P(constellation.WebComponent{Text: text}),
	}})
}
