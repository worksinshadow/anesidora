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

func profilePage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 180, time.Minute, func(r *constellation.Request) string {
		username := strings.TrimSpace(pathValue(r, "username"))
		owner, err := a.DB.UserByUsername(username)
		if err != nil {
			return notFoundPage(a, r, "No such profile", "This account does not exist.")
		}
		viewer, signedIn := auth.CurrentUser(r, a.DB)
		isOwner := signedIn && viewer.ID == owner.ID
		files, err := a.DB.FilesByUser(owner.ID, isOwner)
		if err != nil {
			files = []store.File{}
		}
		grid := []any{}
		if len(files) > 0 {
			for _, f := range files {
				itemChildren := []any{giftCard(f)}
				if isOwner {
					itemChildren = append(itemChildren, elements.Form(constellation.WebComponent{Class: "delete-gift", Attributes: attrs("action", "/api/file/"+f.PublicURL+"/delete", "method", "post", "data-delete-form", ""), Children: []any{
						elements.Button(constellation.WebComponent{Class: "delete-link", Attributes: attrs("type", "submit"), Text: "Remove"}),
					}}))
				}
				grid = append(grid, elements.Div(constellation.WebComponent{Class: "gift-item", Children: itemChildren}))
			}
		} else {
			grid = append(grid, emptyState("No gifts here yet", "When this account shares a file, it will appear on this shelf.", "/upload", "Wrap a gift"))
		}
		joined := formatDate(owner.CreatedAt)
		sectionTitle := "Shared gifts"
		if isOwner {
			sectionTitle = "Your gifts"
		}
		body := elements.Section(constellation.WebComponent{Class: "section", Children: []any{
			elements.Div(constellation.WebComponent{Class: "profile-head", Children: []any{
				elements.Span(constellation.WebComponent{Class: "profile-mark", Text: initial(owner.DisplayName)}),
				elements.Div(constellation.WebComponent{Children: []any{
					elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "Gift keeper"}),
					elements.H1(constellation.WebComponent{Class: "page-title", Text: owner.DisplayName}),
					elements.P(constellation.WebComponent{Class: "profile-meta", Text: "@" + owner.Username + " · joined " + joined + " · " + fmt.Sprintf("%d", len(files)) + " gift" + plural(len(files))}),
				}}),
			}}),
			elements.Div(constellation.WebComponent{Class: "profile-rule"}),
			elements.Div(constellation.WebComponent{Class: "section-head section-head-spaced", Children: []any{
				elements.H2(constellation.WebComponent{Class: "section-title", Text: sectionTitle}),
				ctaLink("/upload", "Wrap a new gift →", "text-link"),
			}}),
			elements.Div(constellation.WebComponent{Class: "gift-grid", Children: grid}),
		}})
		return page(a, r, owner.DisplayName+" · Anesidora", body)
	})
}
