package web

import (
	"fmt"
	"time"

	"anesidora-go/src/app"
	"anesidora-go/src/auth"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

func uploadPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 120, time.Minute, func(r *constellation.Request) string {
		user, _ := auth.CurrentUser(r, a.DB)
		accountNote := elements.P(constellation.WebComponent{Class: "form-footnote", Children: []any{
			"Sending as ", elements.Strong(constellation.WebComponent{Text: user.DisplayName}), ". This gift will appear on your profile.",
		}})

		body := elements.Section(constellation.WebComponent{Class: "section-narrow", Children: []any{
			elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "The wrapping desk"}),
			elements.H1(constellation.WebComponent{Class: "page-title", Text: "Send a gift."}),
			elements.P(constellation.WebComponent{Class: "page-lead", Text: "Choose a file, write a note, and decide how long the link should stay open."}),
			elements.Div(constellation.WebComponent{Class: "desk-grid", Children: []any{
				elements.Div(constellation.WebComponent{Class: "paper-card desk-form", Children: []any{
					elements.Div(constellation.WebComponent{Class: "alert alert-error", Attributes: attrs("id", "upload-errors", "hidden", "")}),
					elements.Div(constellation.WebComponent{Class: "alert alert-success", Attributes: attrs("id", "upload-success", "hidden", "")}),
					elements.Form(constellation.WebComponent{Attributes: attrs("id", "upload-form", "action", "/api/upload", "method", "post", "enctype", "multipart/form-data", "autocomplete", "off", "data-max-upload", fmt.Sprintf("%d", a.Cfg.MaxUpload)), Children: []any{
						elements.Div(constellation.WebComponent{Class: "field", Children: []any{
							elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "gift-kind"), Text: "What are you sharing?"}),
							elements.Select(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "gift-kind", "name", "gift_kind"), Children: []any{
								elements.Option(constellation.WebComponent{Attributes: attrs("value", "file", "selected", ""), Text: "A file — upload it and share a link"}),
								elements.Option(constellation.WebComponent{Attributes: attrs("value", "note", ""), Text: "A note — share text directly"}),
							}}),
						}}),
						elements.Label(constellation.WebComponent{Class: "drop-zone", Attributes: attrs("id", "drop-zone", "for", "file-input"), Children: []any{
							elements.Input(constellation.WebComponent{Attributes: attrs("type", "file", "id", "file-input", "name", "file", "required", "")}),
							elements.Span(constellation.WebComponent{Class: "drop-icon", Attributes: attrs("aria-hidden", "true"), Text: "✦"}),
							elements.Strong(constellation.WebComponent{Attributes: attrs("id", "file-name-display"), Text: "Drop a file here, or click to browse"}),
							elements.Small(constellation.WebComponent{Attributes: attrs("id", "file-size-display"), Text: "Maximum " + app.FormatBytes(a.Cfg.MaxUpload) + " · stored in the Telegram vault"}),
						}}),
						elements.Div(constellation.WebComponent{Class: "field", Attributes: attrs("id", "note-field", "hidden", ""), Children: []any{
							elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "note"), Children: []any{"Your note ", elements.Span(constellation.WebComponent{Class: "field-req", Text: "*"})}}),
							elements.Textarea(constellation.WebComponent{Class: "field-input note-input", Attributes: attrs("id", "note", "name", "note", "rows", "10", "maxlength", "65536", "placeholder", "Write your note here… It can be sealed with a password below.")}),
							elements.Small(constellation.WebComponent{Text: "Up to 64 KB · sealed notes are AES-GCM encrypted before they touch the database"}),
						}}),
						elements.Div(constellation.WebComponent{Class: "field-grid", Children: []any{
							elements.Div(constellation.WebComponent{Class: "field", Children: []any{
								elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "name"), Children: []any{"Gift title ", elements.Span(constellation.WebComponent{Class: "field-req", Text: "*"})}}),
								elements.Input(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "name", "name", "name", "maxlength", "255", "required", "", "placeholder", "Project proposal")}),
							}}),
							elements.Div(constellation.WebComponent{Class: "field", Children: []any{
								elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "expiration"), Text: "Link lifetime"}),
								elements.Select(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "expiration", "name", "expiration"), Children: []any{
									elements.Option(constellation.WebComponent{Attributes: attrs("value", "1h"), Text: "1 hour"}),
									elements.Option(constellation.WebComponent{Attributes: attrs("value", "24h", "selected", ""), Text: "24 hours"}),
									elements.Option(constellation.WebComponent{Attributes: attrs("value", "7d"), Text: "7 days"}),
									elements.Option(constellation.WebComponent{Attributes: attrs("value", "30d"), Text: "30 days"}),
									elements.Option(constellation.WebComponent{Attributes: attrs("value", "lifetime"), Text: "Never expires"}),
									elements.Option(constellation.WebComponent{Attributes: attrs("value", "custom"), Text: "Custom hours…"}),
								}}),
							}}),
						}}),
						elements.Div(constellation.WebComponent{Class: "field", Attributes: attrs("id", "custom-hours-field", "hidden", ""), Children: []any{
							elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "custom_datetime"), Text: "Date & time until expiry"}),
							elements.Input(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "custom_datetime", "name", "custom_datetime", "type", "datetime-local", "min", "5m", "step", "60")}),
							elements.Small(constellation.WebComponent{Text: "Minimum 5 minutes from now"}),
						}}),
						elements.Div(constellation.WebComponent{Class: "field", Children: []any{
							elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "custom_link"), Children: []any{"Custom link ", elements.Span(constellation.WebComponent{Class: "field-optional", Text: "optional"})}}),
							elements.Input(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "custom_link", "name", "custom_link", "type", "text", "minlength", "3", "maxlength", "32", "autocomplete", "off", "spellcheck", "false", "placeholder", "my-custom-gift")}),
							elements.Small(constellation.WebComponent{Attributes: attrs("id", "custom-link-preview"), Text: "Leave blank for a random link · 3–32 characters: letters, numbers, dashes, underscores"}),
						}}),
						elements.Div(constellation.WebComponent{Class: "field", Children: []any{
							elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "description"), Text: "A note for the recipient"}),
							elements.Textarea(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "description", "name", "description", "rows", "3", "maxlength", "2000", "placeholder", "What is inside, and why are you sharing it?")}),
						}}),
						elements.Div(constellation.WebComponent{Class: "field-grid", Children: []any{
							elements.Div(constellation.WebComponent{Class: "field", Children: []any{
								elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "visibility"), Text: "Visibility"}),
								elements.Select(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "visibility", "name", "visibility"), Children: []any{
									elements.Option(constellation.WebComponent{Attributes: attrs("value", "public", "selected", ""), Text: "Public — shown in Discover & search"}),
									elements.Option(constellation.WebComponent{Attributes: attrs("value", "private"), Text: "Private — link only, not listed"}),
								}}),
							}}),
							elements.Div(constellation.WebComponent{Class: "field", Children: []any{
								elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "password"), Children: []any{"Password ", elements.Span(constellation.WebComponent{Class: "field-optional", Text: "optional"})}}),
								elements.Input(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "password", "name", "password", "type", "password", "minlength", "4", "maxlength", "128", "placeholder", "Seal this gift")}),
							}}),
						}}),
						elements.Div(constellation.WebComponent{Class: "progress", Attributes: attrs("id", "progress-container", "hidden", ""), Children: []any{
							elements.Div(constellation.WebComponent{Class: "progress-label", Children: []any{
								elements.Span(constellation.WebComponent{Text: "Wrapping your gift…"}),
								elements.Span(constellation.WebComponent{Attributes: attrs("id", "progress-percent"), Text: "0%"}),
							}}),
							elements.Div(constellation.WebComponent{Class: "progress-track", Children: []any{
								elements.Div(constellation.WebComponent{Class: "progress-fill", Attributes: attrs("id", "progress-bar")}),
							}}),
						}}),
						elements.Button(constellation.WebComponent{Class: "btn btn-primary btn-block", Attributes: attrs("id", "upload-submit", "type", "submit"), Text: "Wrap & create link"}),
					}}),
					accountNote,
				}}),
				elements.Aside(constellation.WebComponent{Class: "desk-aside", Children: []any{
					elements.Div(constellation.WebComponent{Class: "paper-card aside-card", Children: []any{
						elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "How it is kept"}),
						elements.H2(constellation.WebComponent{Class: "aside-title", Text: "A small ritual for sharing"}),
						elements.Ol(constellation.WebComponent{Class: "ritual-list", Children: []any{
							ritual("Upload", "Your file travels to the configured Telegram chat and becomes a stored document."),
							ritual("Seal", "Only metadata lives in the database: title, note, expiry, download count, and a salted password hash."),
							ritual("Deliver", "Recipients get one link. Downloads stream through this server so the bot token stays hidden."),
						}}),
					}}),
					elements.Div(constellation.WebComponent{Class: "paper-card aside-card aside-note", Children: []any{
						elements.Span(constellation.WebComponent{Class: "stamp stamp-open", Text: "You choose who finds it"}),
						elements.P(constellation.WebComponent{Text: "Public gifts appear in Discover and search. Private gifts stay off listings but anyone with the direct link can still open them. Passwords and expirations add extra protection."}),
					}}),
				}}),
			}}),
		}})

		return page(a, r, "Send a gift · Anesidora", body)
	})
}

func ritual(title, text string) string {
	return elements.Li(constellation.WebComponent{Children: []any{
		elements.Strong(constellation.WebComponent{Text: title}),
		elements.Span(constellation.WebComponent{Text: text}),
	}})
}
