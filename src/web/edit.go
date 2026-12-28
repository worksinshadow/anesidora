package web

import (
	"time"

	"anesidora-go/src/app"
	"anesidora-go/src/auth"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

func editPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 120, time.Minute, func(r *constellation.Request) string {
		user, _ := auth.CurrentUser(r, a.DB)
		id := pathValue(r, "id")
		
		f, err := a.DB.FileByPublicURL(id)
		if err != nil {
			return notFoundPage(a, r, "Gift not found", "This gift does not exist or has been removed.")
		}
		
		if f.UserID == nil || *f.UserID != user.ID {
			return notFoundPage(a, r, "Not authorized", "You do not own this gift.")
		}

		expirationValue := ""
		if f.ExpiresAt != nil {
			expirationValue = f.ExpiresAt.Format("2006-01-02T15:04")
		}

		body := elements.Section(constellation.WebComponent{Class: "section-narrow", Children: []any{
			elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "Edit gift"}),
			elements.H1(constellation.WebComponent{Class: "page-title", Text: "Update your gift."}),
			elements.P(constellation.WebComponent{Class: "page-lead", Text: f.Name + " · " + app.FormatBytes(f.SizeBytes)}),
			elements.Div(constellation.WebComponent{Class: "desk-grid", Children: []any{
				elements.Div(constellation.WebComponent{Class: "paper-card desk-form", Children: []any{
					elements.Div(constellation.WebComponent{Class: "alert alert-error", Attributes: attrs("id", "edit-errors", "hidden", "")}),
					elements.Div(constellation.WebComponent{Class: "alert alert-success", Attributes: attrs("id", "edit-success", "hidden", "")}),
					elements.Form(constellation.WebComponent{Attributes: attrs("id", "edit-form", "action", "/api/file/"+id+"/edit", "method", "post"), Children: []any{
						elements.Div(constellation.WebComponent{Class: "field", Children: []any{
							elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "name"), Text: "Gift title"}),
							elements.Input(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "name", "name", "name", "maxlength", "255", "required", "", "value", f.Name)}),
						}}),
						elements.Div(constellation.WebComponent{Class: "field", Children: []any{
							elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "description"), Text: "A note for the recipient"}),
							elements.Textarea(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "description", "name", "description", "rows", "3", "maxlength", "2000"), Text: f.Description}),
						}}),
						elements.Div(constellation.WebComponent{Class: "field-grid", Children: []any{
							elements.Div(constellation.WebComponent{Class: "field", Children: []any{
								elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "visibility"), Text: "Visibility"}),
								elements.Select(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "visibility", "name", "visibility"), Children: []any{
									elements.Option(constellation.WebComponent{Attributes: attrs("value", "public"), Text: "Public — shown in Discover & search"}),
									elements.Option(constellation.WebComponent{Attributes: attrs("value", "private"), Text: "Private — link only, not listed"}),
								}}),
							}}),
							elements.Div(constellation.WebComponent{Class: "field", Children: []any{
								elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "password"), Text: "Password"}),
								elements.Input(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "password", "name", "password", "type", "password", "placeholder", "Leave empty to keep current")}),
							}}),
						}}),
						elements.Div(constellation.WebComponent{Class: "field", Children: []any{
							elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "expiration"), Text: "Link lifetime"}),
							elements.Select(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "expiration", "name", "expiration"), Children: []any{
								elements.Option(constellation.WebComponent{Attributes: attrs("value", ""), Text: "Keep current expiration"}),
								elements.Option(constellation.WebComponent{Attributes: attrs("value", "1h"), Text: "1 hour"}),
								elements.Option(constellation.WebComponent{Attributes: attrs("value", "24h"), Text: "24 hours"}),
								elements.Option(constellation.WebComponent{Attributes: attrs("value", "7d"), Text: "7 days"}),
								elements.Option(constellation.WebComponent{Attributes: attrs("value", "30d"), Text: "30 days"}),
								elements.Option(constellation.WebComponent{Attributes: attrs("value", "lifetime"), Text: "Never expires"}),
								elements.Option(constellation.WebComponent{Attributes: attrs("value", "custom"), Text: "Custom date & time…"}),
							}}),
						}}),
						elements.Div(constellation.WebComponent{Class: "field", Attributes: attrs("id", "custom-hours-field", "hidden", ""), Children: []any{
							elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "custom_datetime"), Text: "Date & time until expiry"}),
							elements.Input(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "custom_datetime", "name", "custom_datetime", "type", "datetime-local", "min", expirationValue)}),
							elements.Small(constellation.WebComponent{Text: "Minimum 5 minutes from now"}),
						}}),
						elements.Button(constellation.WebComponent{Class: "btn btn-primary btn-block", Attributes: attrs("type", "submit"), Text: "Save changes"}),
						elements.A(constellation.WebComponent{Class: "btn btn-quiet btn-block", Attributes: attrs("href", "/gift/"+id), Text: "Cancel"}),
					}}),
				}}),
			}}),
		}})
		return page(a, r, "Edit gift · Anesidora", body)
	})
}
