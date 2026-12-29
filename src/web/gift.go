package web

import (
	"fmt"
	"strings"
	"time"

	"anesidora-go/src/app"
	"anesidora-go/src/auth"
	"anesidora-go/src/store"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

func giftPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 180, time.Minute, func(r *constellation.Request) string {
		id := strings.TrimSpace(pathValue(r, "id"))
		f, err := a.DB.FileByPublicURL(id)
		if err != nil {
			return notFoundPage(a, r, "This gift could not be found", "The link may be mistyped or the gift was removed.")
		}
		
		viewer, signedIn := auth.CurrentUser(r, a.DB)
		isOwner := signedIn && f.UserID != nil && *f.UserID == viewer.ID
		
		if f.Expired() && !isOwner {
			return notFoundPage(a, r, "This gift has faded", "Its lifetime came to an end, so the link is no longer available.")
		}

		secured := f.Sealed()
		isNote := f.IsNote()
		category := "note"
		if !isNote {
			category = app.FileCategory(f.OriginalName)
		}
		var uploader any = elements.Span(constellation.WebComponent{Text: f.UploaderName})
		if f.UserID != nil {
			if user, err := a.DB.UserByID(*f.UserID); err == nil {
				uploader = elements.A(constellation.WebComponent{Class: "text-link", Attributes: attrs("href", "/u/"+user.Username), Text: user.DisplayName})
			}
		}

		// The note body is only embedded for OPEN notes. A sealed note's
		// content never leaves the server without the password.
		openNoteBody := ""
		if isNote && !secured {
			openNoteBody = f.NoteBody
		}

		giftCtx := elements.Input(constellation.WebComponent{Attributes: attrs(
			"type", "hidden",
			"id", "gift-context",
			"data-gift-id", f.PublicURL,
			"data-name", f.Name,
			"data-file", f.OriginalName,
			"data-description", f.Description,
			"data-uploader", f.UploaderName,
			"data-expiration", formattedExpiry(f.ExpiresAt),
			"data-downloads", fmt.Sprintf("%d", f.Downloads),
			"data-size", app.FormatBytes(f.SizeBytes),
			"data-category", category,
			"data-created", formatDate(f.CreatedAt),
			"data-secured", fmt.Sprintf("%t", secured),
			"data-kind", f.Kind,
			"data-note", openNoteBody,
		)})

		if secured {
			kindWord := "gift"
			if isNote {
				kindWord = "note"
			}
			body := elements.Section(constellation.WebComponent{Class: "section-narrow", Children: []any{
				elements.Div(constellation.WebComponent{Class: "paper-card gift-shell", Children: []any{
					elements.Div(constellation.WebComponent{Class: "gate", Attributes: attrs("id", "gift-gate"), Children: []any{
						elements.Span(constellation.WebComponent{Class: "seal-large", Attributes: attrs("aria-hidden", "true"), Text: "A"}),
						elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "Sealed " + kindWord}),
						elements.H1(constellation.WebComponent{Class: "page-title", Text: "A password keeps this one."}),
						elements.P(constellation.WebComponent{Class: "page-lead", Text: f.Name + " · " + app.TimeLeft(f.ExpiresAt)}),
						elements.Div(constellation.WebComponent{Class: "alert alert-error", Attributes: attrs("id", "unlock-error", "hidden", "")}),
						elements.Form(constellation.WebComponent{Class: "unlock-form", Attributes: attrs("id", "unlock-form", "data-gift-id", f.PublicURL), Children: []any{
							elements.Input(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "unlock-password", "name", "password", "type", "password", "required", "", "placeholder", "Enter the password", "autocomplete", "current-password")}),
							elements.Button(constellation.WebComponent{Class: "btn btn-primary", Attributes: attrs("type", "submit"), Text: "Open "+kindWord}),
						}}),
					}}),
					elements.Div(constellation.WebComponent{Attributes: attrs("id", "gift-details", "hidden", "")}),
					giftCtx,
				}}),
			}})
			return page(a, r, "Sealed "+kindWord+" · Anesidora", body)
		}

		details := giftDetailsMarkup(f, category, uploader, true, isOwner)
		if isNote {
			details = noteDetailsMarkup(f, uploader)
		}
		body := elements.Section(constellation.WebComponent{Class: "section-narrow", Children: []any{
			elements.Div(constellation.WebComponent{Class: "paper-card gift-shell", Children: []any{
				details,
				giftCtx,
			}}),
		}})
		return page(a, r, f.Name+" · Anesidora", body)
	})
}

// noteDetailsMarkup renders an open (unsealed) text note gift.
func noteDetailsMarkup(f store.File, uploader any) string {
	eyebrow := "Shared note"
	status := elements.Span(constellation.WebComponent{Class: "stamp stamp-open", Text: "Open link"})
	header := elements.Div(constellation.WebComponent{Class: "gift-head", Children: []any{
		elements.Span(constellation.WebComponent{Class: "file-emblem emblem-large emblem-note", Attributes: attrs("aria-hidden", "true"), Text: categoryGlyph("note")}),
		elements.Div(constellation.WebComponent{Class: "gift-head-text", Children: []any{
			elements.Span(constellation.WebComponent{Class: "eyebrow", Text: eyebrow}),
			elements.H1(constellation.WebComponent{Class: "gift-title-large", Text: f.Name}),
		}}),
	}})
	description := strings.TrimSpace(f.Description)
	byLine := []any{}
	if description != "" {
		byLine = append(byLine, elements.P(constellation.WebComponent{Class: "gift-note-lead", Text: description}))
	}
	byLine = append(byLine, elements.P(constellation.WebComponent{Class: "gift-by", Children: []any{"Shared by ", uploader}}))

	return header + elements.Div(constellation.WebComponent{Class: "gift-detail-body", Children: []any{
		elements.Div(constellation.WebComponent{Class: "note-content", Children: []any{
			elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "The note"}),
			elements.Div(constellation.WebComponent{Class: "note-text", Text: f.NoteBody}),
		}}),
		elements.Div(constellation.WebComponent{Class: "gift-note-box", Children: byLine}),
		elements.Div(constellation.WebComponent{Class: "gift-facts", Children: []any{
			fact("Expires", formattedExpiry(f.ExpiresAt)),
			fact("Shared on", formatDate(f.CreatedAt)),
			elements.Div(constellation.WebComponent{Children: []any{elements.Span(constellation.WebComponent{Text: "Status"}), elements.Strong(constellation.WebComponent{Children: []any{status}})}}),
		}}),
		elements.Div(constellation.WebComponent{Class: "gift-actions", Children: []any{
			elements.Button(constellation.WebComponent{Class: "btn btn-primary", Attributes: attrs("id", "copy-note-btn", "type", "button"), Text: "Copy note"}),
			elements.Button(constellation.WebComponent{Class: "btn btn-outline", Attributes: attrs("id", "copy-btn", "type", "button"), Text: "Copy link"}),
			elements.A(constellation.WebComponent{Class: "btn btn-quiet", Attributes: attrs("href", "/gift/"+f.PublicURL+"/edit"), Text: "Edit"}),
			elements.A(constellation.WebComponent{Class: "btn btn-quiet", Attributes: attrs("href", "/upload"), Text: "Send your own"}),
		}}),
		elements.Div(constellation.WebComponent{Class: "alert", Attributes: attrs("id", "gift-action-message", "hidden", "")}),
	}})
}

func giftDetailsMarkup(f store.File, category string, uploader any, includeHeader bool, isOwner bool) string {
	var header string
	if includeHeader {
		header = elements.Div(constellation.WebComponent{Class: "gift-head", Children: []any{
			elements.Span(constellation.WebComponent{Class: "file-emblem emblem-large emblem-" + category, Attributes: attrs("aria-hidden", "true"), Text: categoryGlyph(category)}),
			elements.Div(constellation.WebComponent{Class: "gift-head-text", Children: []any{
				elements.Span(constellation.WebComponent{Class: "eyebrow", Text: strings.ToUpper(category) + " gift"}),
				elements.H1(constellation.WebComponent{Class: "gift-title-large", Text: f.Name}),
				elements.P(constellation.WebComponent{Class: "gift-sub", Text: f.OriginalName + " · " + app.FormatBytes(f.SizeBytes)}),
			}}),
		}})
	}
	description := strings.TrimSpace(f.Description)
	if description == "" {
		description = "The sender left no note."
	}
	status := elements.Span(constellation.WebComponent{Class: "stamp stamp-open", Text: "Open link"})
	if f.PasswordHash != nil && *f.PasswordHash != "" {
		status = elements.Span(constellation.WebComponent{Class: "stamp stamp-sealed", Text: "Unsealed"})
	}
	return header + elements.Div(constellation.WebComponent{Class: "gift-detail-body", Children: []any{
		elements.Div(constellation.WebComponent{Class: "gift-note-box", Children: []any{
			elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "Note from the sender"}),
			elements.P(constellation.WebComponent{Text: description}),
			elements.P(constellation.WebComponent{Class: "gift-by", Children: []any{"Shared by ", uploader}}),
		}}),
		elements.Div(constellation.WebComponent{Class: "gift-facts", Children: []any{
			fact("Expires", formattedExpiry(f.ExpiresAt)),
			fact("Downloads", fmt.Sprintf("%d", f.Downloads), "id", "gift-downloads"),
			fact("Shared on", formatDate(f.CreatedAt)),
			elements.Div(constellation.WebComponent{Children: []any{elements.Span(constellation.WebComponent{Text: "Status"}), elements.Strong(constellation.WebComponent{Children: []any{status}})}}),
		}}),
		elements.Div(constellation.WebComponent{Class: "gift-actions", Children: []any{
			elements.Button(constellation.WebComponent{Class: "btn btn-primary", Attributes: attrs("id", "download-btn", "type", "button"), Text: "Download gift"}),
			elements.Button(constellation.WebComponent{Class: "btn btn-outline", Attributes: attrs("id", "copy-btn", "type", "button"), Text: "Copy link"}),
			elements.A(constellation.WebComponent{Class: "btn btn-quiet", Attributes: attrs("href", "/gift/"+f.PublicURL+"/edit"), Text: "Edit"}),
			elements.A(constellation.WebComponent{Class: "btn btn-quiet", Attributes: attrs("href", "/upload"), Text: "Send your own"}),
		}}),
		elements.Div(constellation.WebComponent{Class: "alert", Attributes: attrs("id", "gift-action-message", "hidden", "")}),
	}})
}

func fact(label, value string, extra ...string) string {
	strongAttrs := map[string]string{}
	for i := 0; i+1 < len(extra); i += 2 {
		strongAttrs[extra[i]] = extra[i+1]
	}
	return elements.Div(constellation.WebComponent{Children: []any{
		elements.Span(constellation.WebComponent{Text: label}),
		elements.Strong(constellation.WebComponent{Attributes: strongAttrs, Text: value}),
	}})
}

func formattedExpiry(exp *time.Time) string {
	if exp == nil {
		return "Never"
	}
	return formatDate(*exp) + " (" + app.TimeLeft(exp) + ")"
}
