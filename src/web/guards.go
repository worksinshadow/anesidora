package web

import (
	"net/http"

	"anesidora-go/src/app"
	"anesidora-go/src/auth"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/middleware"
)

// guardedPage renders a page after an auth check. Constellation's HandlerWeb
// cannot set a status code or headers (it always writes 200 HTML), so this uses
// HandlerApi to issue a real redirect when access is blocked and WebParser to
// render the page otherwise.
func guardedPage(title string, next constellation.HandlerWeb, check func(*constellation.Request) (string, bool)) constellation.HandlerApi {
	return func(r *constellation.Request, w constellation.Response) {
		if target, blocked := check(r); blocked {
			http.Redirect(w, (*http.Request)(r), target, http.StatusSeeOther)
			return
		}
		middleware.WebParser(w, nil, title, next(r))
	}
}

// guestOnlyPage redirects signed-in visitors away from auth pages.
func guestOnlyPage(a *app.App, title string, next constellation.HandlerWeb) constellation.HandlerApi {
	return guardedPage(title, next, func(r *constellation.Request) (string, bool) {
		if user, ok := auth.CurrentUser(r, a.DB); ok {
			target := app.SafeRedirect("/u/"+user.Username, (*http.Request)(r).URL.Query().Get("next"))
			return target, true
		}
		return "", false
	})
}

// authRequiredPage redirects anonymous visitors to the sign-in page.
func authRequiredPage(a *app.App, title, loginURL string, next constellation.HandlerWeb) constellation.HandlerApi {
	return guardedPage(title, next, func(r *constellation.Request) (string, bool) {
		if _, ok := auth.CurrentUser(r, a.DB); !ok {
			return loginURL, true
		}
		return "", false
	})
}
