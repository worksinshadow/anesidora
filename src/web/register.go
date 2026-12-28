package web

import (
	"time"

	"anesidora-go/src/app"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

func registerPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 120, time.Minute, func(r *constellation.Request) string {
		body := elements.Section(constellation.WebComponent{Class: "auth-section", Children: []any{
			elements.Div(constellation.WebComponent{Class: "paper-card auth-card", Children: []any{
				elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "Join the vault"}),
				elements.H1(constellation.WebComponent{Class: "page-title", Text: "Create an account"}),
				elements.P(constellation.WebComponent{Class: "page-lead", Text: "A profile to collect the gifts you send."}),
				elements.Div(constellation.WebComponent{Class: "alert alert-error", Attributes: attrs("data-form-error", "", "hidden", "")}),
				elements.Form(constellation.WebComponent{Class: "auth-form", Attributes: attrs("data-auth-form", "", "action", "/api/register", "method", "post"), Children: []any{
					nextField(r),
					field("username", "Username", "text", attrs("id", "username", "name", "username", "required", "", "minlength", "3", "maxlength", "32", "pattern", "[A-Za-z0-9_]{3,32}", "autocomplete", "username", "placeholder", "3–32 letters, numbers, _")),
					field("display_name", "Display name", "text", attrs("id", "display_name", "name", "display_name", "maxlength", "80", "autocomplete", "name", "placeholder", "How your name appears")),
					field("password", "Password", "password", attrs("id", "password", "name", "password", "type", "password", "required", "", "minlength", "8", "autocomplete", "new-password")),
					field("password_confirmation", "Confirm password", "password", attrs("id", "password_confirmation", "name", "password_confirmation", "type", "password", "required", "", "minlength", "8", "autocomplete", "new-password")),
					elements.Button(constellation.WebComponent{Class: "btn btn-primary btn-block", Attributes: attrs("type", "submit"), Text: "Create account"}),
				}}),
				elements.P(constellation.WebComponent{Class: "auth-switch", Children: []any{"Already have one? ", elements.A(constellation.WebComponent{Class: "text-link", Attributes: attrs("href", "/login"), Text: "Sign in"})}}),
			}}),
		}})
		return page(a, r, "Create account · Anesidora", body)
	})
}
