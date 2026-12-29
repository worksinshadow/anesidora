package api

import (
	"anesidora-go/src/app"

	"github.com/RyannKim327/constellation"
)

// Endpoints returns the JSON API and file-transfer routes.
func Endpoints(a *app.App) []constellation.Endpoint {
	return []constellation.Endpoint{
		// Static aliases (layout references root paths)
		{Path: "/app.js", Method: constellation.GET, Handler: constellation.HandlerSetup{Api: serveStaticFile("app.js", "application/javascript; charset=utf-8")}},
		{Path: "/logo.svg", Method: constellation.GET, Handler: constellation.HandlerSetup{Api: serveStaticFile("logo.svg", "image/svg+xml")}},

		{Path: "/api/health", Method: constellation.GET, Handler: constellation.HandlerSetup{Api: apiHealth(a)}},
		{Path: "/api/files/top", Method: constellation.GET, Handler: constellation.HandlerSetup{Api: apiTopFiles(a)}},
		{Path: "/api/files/public", Method: constellation.GET, Handler: constellation.HandlerSetup{Api: apiPublicFiles(a)}},
		{Path: "/api/files/search/{query}", Method: constellation.GET, Handler: constellation.HandlerSetup{Api: apiSearchFiles(a)}},
		{Path: "/api/files/search", Method: constellation.GET, Handler: constellation.HandlerSetup{Api: apiSearchFiles(a)}},
		{Path: "/api/file/{id}", Method: constellation.GET, Handler: constellation.HandlerSetup{Api: apiFileInfo(a)}},
		{Path: "/api/file/{id}", Method: constellation.POST, Handler: constellation.HandlerSetup{Api: apiUnlockFile(a)}},
		{Path: "/api/file/{id}/download", Method: constellation.POST, Handler: constellation.HandlerSetup{Api: apiDownload(a)}},
		{Path: "/api/file/{id}/download", Method: constellation.GET, Handler: constellation.HandlerSetup{Api: apiDownload(a)}},
		{Path: "/api/file/{id}/delete", Method: constellation.POST, Handler: constellation.HandlerSetup{Api: apiDeleteFile(a)}},
		{Path: "/api/file/{id}", Method: constellation.DELETE, Handler: constellation.HandlerSetup{Api: apiDeleteFile(a)}},
		{Path: "/api/file/{id}/edit", Method: constellation.POST, Handler: constellation.HandlerSetup{Api: apiEditFile(a)}},
		{Path: "/api/upload", Method: constellation.POST, Handler: constellation.HandlerSetup{Api: apiUpload(a)}},
		{Path: "/api/note", Method: constellation.POST, Handler: constellation.HandlerSetup{Api: apiNote(a)}},
		{Path: "/api/register", Method: constellation.POST, Handler: constellation.HandlerSetup{Api: apiRegister(a)}},
		{Path: "/api/login", Method: constellation.POST, Handler: constellation.HandlerSetup{Api: apiLogin(a)}},
		{Path: "/logout", Method: constellation.POST, Handler: constellation.HandlerSetup{Api: apiLogout(a)}},
		{Path: "/logout", Method: constellation.GET, Handler: constellation.HandlerSetup{Api: apiLogout(a)}},
	}
}
