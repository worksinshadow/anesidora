package web

import (
	"time"

	"anesidora-go/src/app"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

func loginPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 120, time.Minute, func(r *constellation.Request) string {
		body := elements.Section(constellation.WebComponent{Class: "auth-section", Children: []any{
			elements.Div(constellation.WebComponent{Class: "paper-card auth-card", Children: []any{
				elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "Welcome back"}),
				elements.H1(constellation.WebComponent{Class: "page-title", Text: "Sign in"}),
				elements.P(constellation.WebComponent{Class: "page-lead", Text: "Keep your gifts together on your own shelf."}),
				elements.Div(constellation.WebComponent{Class: "alert alert-error", Attributes: attrs("data-form-error", "", "hidden", "")}),
				elements.Form(constellation.WebComponent{Class: "auth-form", Attributes: attrs("data-auth-form", "", "action", "/api/login", "method", "post"), Children: []any{
					nextField(r),
					field("username", "Username", "text", attrs("id", "username", "name", "username", "required", "", "autocomplete", "username")),
					field("password", "Password", "password", attrs("id", "password", "name", "password", "type", "password", "required", "", "autocomplete", "current-password")),
					elements.Button(constellation.WebComponent{Class: "btn btn-primary btn-block", Attributes: attrs("type", "submit"), Text: "Sign in"}),
				}}),
				elements.P(constellation.WebComponent{Class: "auth-switch", Children: []any{"New here? ", elements.A(constellation.WebComponent{Class: "text-link", Attributes: attrs("href", "/register"), Text: "Create an account"})}}),
			}}),
		}})
		return page(a, r, "Sign in · Anesidora", body)
	})
}
