package web

import (
	"time"

	"anesidora-go/src/app"
	"anesidora-go/src/store"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

func homePage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 180, time.Minute, func(r *constellation.Request) string {
		files, err := a.DB.PublicFiles(8, "downloads")
		if err != nil {
			files = []store.File{}
		}
		cards := []any{}
		if len(files) > 0 {
			for _, f := range files {
				cards = append(cards, giftCard(f))
			}
		} else {
			cards = append(cards, emptyState("No gifts on the shelf yet", "Be the first to wrap a file and share a link.", "/upload", "Send the first gift"))
		}

		body := elements.Section(constellation.WebComponent{Class: "hero", Children: []any{
			elements.Div(constellation.WebComponent{Class: "hero-copy", Children: []any{
				elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "A quieter way to share"}),
				elements.H1(constellation.WebComponent{Class: "hero-title", Children: []any{"Files, wrapped as ", elements.Em(constellation.WebComponent{Text: "gifts."})}}),
				elements.P(constellation.WebComponent{Class: "hero-lead", Text: "Give every file a name, a note, and a promise. Anesidora keeps the bytes in a Telegram vault and hands out a single link that can be sealed with a password or set to fade with time."}),
				elements.Div(constellation.WebComponent{Class: "hero-actions", Children: []any{
					ctaLink("/upload", "Wrap a gift", "btn btn-primary"),
					ctaLink("/about", "How it works", "btn btn-outline"),
				}}),
				elements.P(constellation.WebComponent{Class: "hero-footnote", Text: "Sign in to send · Up to " + app.FormatBytes(a.Cfg.MaxUpload) + " per gift"}),
			}}),
			elements.Div(constellation.WebComponent{Class: "hero-art", Attributes: attrs("aria-hidden", "true"), Children: []any{
				elements.Div(constellation.WebComponent{Class: "parcel", Children: []any{
					elements.Div(constellation.WebComponent{Class: "parcel-ribbon parcel-ribbon-v"}),
					elements.Div(constellation.WebComponent{Class: "parcel-ribbon parcel-ribbon-h"}),
					elements.Div(constellation.WebComponent{Class: "parcel-seal", Text: "A"}),
					elements.Div(constellation.WebComponent{Class: "parcel-label", Children: []any{
						elements.Small(constellation.WebComponent{Text: "ANESIDORA · GIFT No. 001"}),
						elements.Strong(constellation.WebComponent{Text: "project-notes.pdf"}),
						elements.Span(constellation.WebComponent{Text: "Sealed with care · 24 hours"}),
					}}),
				}}),
			}}),
		}}) + elements.Section(constellation.WebComponent{Class: "section", Children: []any{
			elements.Div(constellation.WebComponent{Class: "section-head", Children: []any{
				elements.Div(constellation.WebComponent{Children: []any{
					elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "From the shelf"}),
					elements.H2(constellation.WebComponent{Class: "section-title", Text: "Popular gifts"}),
				}}),
				elements.A(constellation.WebComponent{Class: "text-link", Attributes: attrs("href", "/files"), Text: "Browse all gifts →"}),
			}}),
			elements.Div(constellation.WebComponent{Class: "gift-grid", Children: cards}),
		}}) + elements.Section(constellation.WebComponent{Class: "section", Children: []any{
			elements.Div(constellation.WebComponent{Class: "promise-strip", Children: []any{
				promise("01", "Name & note", "Every file arrives with a title and a short message, never a bare attachment."),
				promise("02", "Seal & expiry", "Add a password or let the link expire after an hour, a day, a week, or a month."),
				promise("03", "Kept in Telegram", "Downloads are proxied from the Telegram vault, so your bot token stays private."),
			}}),
		}})

		return page(a, r, "Anesidora · Files, wrapped as gifts", body)
	})
}

func promise(num, title, text string) string {
	return elements.Div(constellation.WebComponent{Class: "promise", Children: []any{
		elements.Span(constellation.WebComponent{Class: "promise-num", Text: num}),
		elements.H3(constellation.WebComponent{Text: title}),
		elements.P(constellation.WebComponent{Text: text}),
	}})
}
