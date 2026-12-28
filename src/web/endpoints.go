package web

import (
	"anesidora-go/src/app"

	"github.com/RyannKim327/constellation"
)

// Endpoints returns the HTML pages of Anesidora.
func Endpoints(a *app.App) []constellation.Endpoint {
	return []constellation.Endpoint{
		{Path: "/", Method: constellation.GET, Title: "Anesidora · Files, wrapped as gifts", Handler: constellation.HandlerSetup{Web: homePage(a)}},
		{Path: "/about", Method: constellation.GET, Title: "About · Anesidora", Handler: constellation.HandlerSetup{Web: aboutPage(a)}},
		{Path: "/files", Method: constellation.GET, Title: "Discover · Anesidora", Handler: constellation.HandlerSetup{Web: filesPage(a)}},
		{Path: "/upload", Method: constellation.GET, Title: "Send a gift · Anesidora", Handler: constellation.HandlerSetup{Api: authRequiredPage(a, "Send a gift · Anesidora", "/login?next=/upload", uploadPage(a))}},
		{Path: "/gift/{id}", Method: constellation.GET, Title: "Gift · Anesidora", Handler: constellation.HandlerSetup{Web: giftPage(a)}},
		{Path: "/gift/{id}/edit", Method: constellation.GET, Title: "Edit gift · Anesidora", Handler: constellation.HandlerSetup{Api: authRequiredPage(a, "Edit gift · Anesidora", "/login", editPage(a))}},
		{Path: "/search", Method: constellation.GET, Title: "Search · Anesidora", Handler: constellation.HandlerSetup{Web: searchPage(a)}},
		{Path: "/search/{query}", Method: constellation.GET, Title: "Search · Anesidora", Handler: constellation.HandlerSetup{Web: searchPage(a)}},
		{Path: "/u/{username}", Method: constellation.GET, Title: "Profile · Anesidora", Handler: constellation.HandlerSetup{Web: profilePage(a)}},
		{Path: "/login", Method: constellation.GET, Title: "Sign in · Anesidora", Handler: constellation.HandlerSetup{Api: guestOnlyPage(a, "Sign in · Anesidora", loginPage(a))}},
		{Path: "/register", Method: constellation.GET, Title: "Create account · Anesidora", Handler: constellation.HandlerSetup{Api: guestOnlyPage(a, "Create account · Anesidora", registerPage(a))}},
	}
}

func ErrorPages(a *app.App) constellation.ErrorPages {
	return constellation.ErrorPages{
		NotFound: func(r *constellation.Request) string {
			return notFoundPage(a, r, "Page not found", "This corner of the vault does not exist.")
		},
		Forbidden: func(r *constellation.Request) string {
			return notFoundPage(a, r, "Not permitted", "You do not have access to this page.")
		},
	}
}
