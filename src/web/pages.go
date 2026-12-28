package web

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"anesidora-go/src/app"
	"anesidora-go/src/auth"
	"anesidora-go/src/store"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

func pathValue(r *constellation.Request, key string) string {
	return (*http.Request)(r).PathValue(key)
}

func throttleWeb(a *app.App, max int, window time.Duration, next constellation.HandlerWeb) constellation.HandlerWeb {
	return func(r *constellation.Request) string {
		if !a.Limiter.Allow("web:"+app.ClientIP((*http.Request)(r)), max, window) {
			return page(a, r, "Slow down", elements.Section(constellation.WebComponent{
				Class: "section-narrow",
				Children: []any{
					elements.Div(constellation.WebComponent{
						Class: "empty-state",
						Children: []any{
							elements.Span(constellation.WebComponent{Class: "empty-mark", Text: "✧"}),
							elements.H3(constellation.WebComponent{Text: "Too many requests"}),
							elements.P(constellation.WebComponent{Text: "Take a breath and try again in a moment."}),
						},
					}),
				},
			}))
		}
		return next(r)
	}
}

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
				elements.P(constellation.WebComponent{Class: "hero-footnote", Text: "No account required · Up to " + app.FormatBytes(a.Cfg.MaxUpload) + " per gift"}),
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

func uploadPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 120, time.Minute, func(r *constellation.Request) string {
		user, signedIn := auth.CurrentUser(r, a.DB)
		uploaderField := elements.Div(constellation.WebComponent{Class: "field", Children: []any{
			elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "uploader"), Children: []any{"Your name ", elements.Span(constellation.WebComponent{Class: "field-optional", Text: "optional"})}}),
			elements.Input(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "uploader", "name", "uploader", "maxlength", "80", "placeholder", "Anonymous")}),
		}})
		accountNote := elements.P(constellation.WebComponent{Class: "form-footnote", Text: "You are sharing as a guest. Sign in to attach gifts to your profile."})
		if signedIn {
			uploaderField = elements.Input(constellation.WebComponent{Attributes: attrs("type", "hidden", "name", "uploader", "value", "")})
			accountNote = elements.P(constellation.WebComponent{Class: "form-footnote", Children: []any{"Sending as ", elements.Strong(constellation.WebComponent{Text: user.DisplayName}), ". This gift will appear on your profile."}})
		}

		body := elements.Section(constellation.WebComponent{Class: "section-narrow", Children: []any{
			elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "The wrapping desk"}),
			elements.H1(constellation.WebComponent{Class: "page-title", Text: "Send a gift."}),
			elements.P(constellation.WebComponent{Class: "page-lead", Text: "Choose a file, write a note, and decide how long the link should stay open."}),
			elements.Div(constellation.WebComponent{Class: "desk-grid", Children: []any{
				elements.Div(constellation.WebComponent{Class: "paper-card desk-form", Children: []any{
					elements.Div(constellation.WebComponent{Class: "alert alert-error", Attributes: attrs("id", "upload-errors", "hidden", "")}),
					elements.Div(constellation.WebComponent{Class: "alert alert-success", Attributes: attrs("id", "upload-success", "hidden", "")}),
					elements.Form(constellation.WebComponent{Attributes: attrs("id", "upload-form", "action", "/api/upload", "method", "post", "enctype", "multipart/form-data", "autocomplete", "off"), Children: []any{
						elements.Label(constellation.WebComponent{Class: "drop-zone", Attributes: attrs("id", "drop-zone", "for", "file-input"), Children: []any{
							elements.Input(constellation.WebComponent{Attributes: attrs("type", "file", "id", "file-input", "name", "file", "required", "")}),
							elements.Span(constellation.WebComponent{Class: "drop-icon", Attributes: attrs("aria-hidden", "true"), Text: "✦"}),
							elements.Strong(constellation.WebComponent{Attributes: attrs("id", "file-name-display"), Text: "Drop a file here, or click to browse"}),
							elements.Small(constellation.WebComponent{Attributes: attrs("id", "file-size-display"), Text: "Maximum " + app.FormatBytes(a.Cfg.MaxUpload) + " · stored in the Telegram vault"}),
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
							elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "custom_hours"), Text: "Hours until expiry (1–8760)"}),
							elements.Input(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "custom_hours", "name", "custom_hours", "type", "number", "min", "1", "max", "8760", "placeholder", "48")}),
						}}),
						elements.Div(constellation.WebComponent{Class: "field", Children: []any{
							elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "description"), Text: "A note for the recipient"}),
							elements.Textarea(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "description", "name", "description", "rows", "3", "maxlength", "2000", "placeholder", "What is inside, and why are you sharing it?")}),
						}}),
						elements.Div(constellation.WebComponent{Class: "field-grid", Children: []any{
							elements.Div(constellation.WebComponent{Class: "field", Children: []any{
								elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", "password"), Children: []any{"Password ", elements.Span(constellation.WebComponent{Class: "field-optional", Text: "optional"})}}),
								elements.Input(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "password", "name", "password", "type", "password", "minlength", "4", "maxlength", "128", "placeholder", "Seal this gift")}),
							}}),
							uploaderField,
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
						elements.Span(constellation.WebComponent{Class: "stamp stamp-open", Text: "Private by default"}),
						elements.P(constellation.WebComponent{Text: "Protected and expired gifts never appear in Discover or search results."}),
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

func giftPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 180, time.Minute, func(r *constellation.Request) string {
		id := strings.TrimSpace(pathValue(r, "id"))
		f, err := a.DB.FileByPublicURL(id)
		if err != nil {
			return notFoundPage(a, r, "This gift could not be found", "The link may be mistyped or the gift was removed.")
		}
		if f.Expired() {
			return notFoundPage(a, r, "This gift has faded", "Its lifetime came to an end, so the link is no longer available.")
		}

		secured := f.PasswordHash != nil && *f.PasswordHash != ""
		category := app.FileCategory(f.OriginalName)
		var uploader any = elements.Span(constellation.WebComponent{Text: f.UploaderName})
		if f.UserID != nil {
			if user, err := a.DB.UserByID(*f.UserID); err == nil {
				uploader = elements.A(constellation.WebComponent{Class: "text-link", Attributes: attrs("href", "/u/"+user.Username), Text: user.DisplayName})
			}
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
		)})

		if secured {
			body := elements.Section(constellation.WebComponent{Class: "section-narrow", Children: []any{
				elements.Div(constellation.WebComponent{Class: "paper-card gift-shell", Children: []any{
					elements.Div(constellation.WebComponent{Class: "gate", Attributes: attrs("id", "gift-gate"), Children: []any{
						elements.Span(constellation.WebComponent{Class: "seal-large", Attributes: attrs("aria-hidden", "true"), Text: "A"}),
						elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "Sealed gift"}),
						elements.H1(constellation.WebComponent{Class: "page-title", Text: "A password keeps this one."}),
						elements.P(constellation.WebComponent{Class: "page-lead", Text: f.Name + " · " + app.TimeLeft(f.ExpiresAt)}),
						elements.Div(constellation.WebComponent{Class: "alert alert-error", Attributes: attrs("id", "unlock-error", "hidden", "")}),
						elements.Form(constellation.WebComponent{Class: "unlock-form", Attributes: attrs("id", "unlock-form", "data-gift-id", f.PublicURL), Children: []any{
							elements.Input(constellation.WebComponent{Class: "field-input", Attributes: attrs("id", "unlock-password", "name", "password", "type", "password", "required", "", "placeholder", "Enter the password", "autocomplete", "current-password")}),
							elements.Button(constellation.WebComponent{Class: "btn btn-primary", Attributes: attrs("type", "submit"), Text: "Open gift"}),
						}}),
					}}),
					elements.Div(constellation.WebComponent{Attributes: attrs("id", "gift-details", "hidden", "")}),
					giftCtx,
				}}),
			}})
			return page(a, r, "Sealed gift · Anesidora", body)
		}

		body := elements.Section(constellation.WebComponent{Class: "section-narrow", Children: []any{
			elements.Div(constellation.WebComponent{Class: "paper-card gift-shell", Children: []any{
				giftDetailsMarkup(f, category, uploader, true),
				giftCtx,
			}}),
		}})
		return page(a, r, f.Name+" · Anesidora", body)
	})
}

func giftDetailsMarkup(f store.File, category string, uploader any, includeHeader bool) string {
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

func filesPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 180, time.Minute, func(r *constellation.Request) string {
		files, err := a.DB.PublicFiles(24, "created_at")
		if err != nil {
			files = []store.File{}
		}
		grid := []any{}
		if len(files) > 0 {
			for _, f := range files {
				grid = append(grid, giftCard(f))
			}
		} else {
			grid = append(grid, emptyState("The shelf is empty", "Public, unexpired gifts will appear here.", "/upload", "Wrap a gift"))
		}
		body := elements.Section(constellation.WebComponent{Class: "section", Children: []any{
			elements.Div(constellation.WebComponent{Class: "section-head", Children: []any{
				elements.Div(constellation.WebComponent{Children: []any{
					elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "Open gifts"}),
					elements.H1(constellation.WebComponent{Class: "page-title", Text: "Discover"}),
				}}),
				elements.Form(constellation.WebComponent{Class: "search-box", Attributes: attrs("action", "/search", "method", "get"), Children: []any{
					elements.Input(constellation.WebComponent{Class: "field-input", Attributes: attrs("type", "search", "name", "q", "placeholder", "Search gifts…", "aria-label", "Search gifts")}),
					elements.Button(constellation.WebComponent{Class: "btn btn-small btn-primary", Attributes: attrs("type", "submit"), Text: "Search"}),
				}}),
			}}),
			elements.Div(constellation.WebComponent{Class: "gift-grid", Children: grid}),
		}})
		return page(a, r, "Discover · Anesidora", body)
	})
}

func searchPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 180, time.Minute, func(r *constellation.Request) string {
		query := strings.TrimSpace((*http.Request)(r).URL.Query().Get("q"))
		if query == "" {
			query = strings.TrimSpace(pathValue(r, "query"))
		}
		if decoded, err := url.QueryUnescape(query); err == nil {
			query = decoded
		}
		if len(query) > 100 {
			query = query[:100]
		}
		files := []store.File{}
		if query != "" {
			if found, err := a.DB.SearchFiles(query, 24); err == nil {
				files = found
			}
		}
		grid := []any{}
		if len(files) > 0 {
			for _, f := range files {
				grid = append(grid, giftCard(f))
			}
		} else {
			grid = append(grid, emptyState("Nothing matched", "Try a different word, or wrap a new gift yourself.", "/upload", "Wrap a gift"))
		}
		heading := "Search gifts"
		if query != "" {
			heading = "Results for “" + query + "”"
		}
		body := elements.Section(constellation.WebComponent{Class: "section", Children: []any{
			elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "Find a gift"}),
			elements.H1(constellation.WebComponent{Class: "page-title", Text: heading}),
			elements.Form(constellation.WebComponent{Class: "search-box search-box-standalone", Attributes: attrs("action", "/search", "method", "get"), Children: []any{
				elements.Input(constellation.WebComponent{Class: "field-input", Attributes: attrs("type", "search", "name", "q", "value", query, "placeholder", "Search by title or note…", "aria-label", "Search gifts")}),
				elements.Button(constellation.WebComponent{Class: "btn btn-small btn-primary", Attributes: attrs("type", "submit"), Text: "Search"}),
			}}),
			elements.Div(constellation.WebComponent{Class: "gift-grid", Children: grid}),
		}})
		return page(a, r, "Search · Anesidora", body)
	})
}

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

func aboutPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 180, time.Minute, func(r *constellation.Request) string {
		body := elements.Section(constellation.WebComponent{Class: "section-narrow", Children: []any{
			elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "The idea"}),
			elements.H1(constellation.WebComponent{Class: "page-title", Text: "Sharing, with a little more care."}),
			elements.P(constellation.WebComponent{Class: "page-lead", Text: "Anesidora was named after the Greek giver of gifts. This Go edition keeps the heart of the original: a file is never just a download link, it is something wrapped, named, and entrusted to someone else."}),
			elements.Div(constellation.WebComponent{Class: "profile-rule"}),
			elements.Div(constellation.WebComponent{Class: "about-grid", Children: []any{
				aboutCard("01 · Presentation", "Warm paper, pine ink", "Instead of a neon night sky, this edition uses a warm archival palette — parchment surfaces, deep pine ink, a brass accent, and wax-seal stamps — so a gift feels handled rather than broadcast."),
				aboutCard("02 · Storage", "Telegram as the vault", "File bytes are sent to a Telegram chat via the Bot API and referenced by their file_id. The database keeps only metadata. Downloads stream through this server, so the bot token is never handed to visitors."),
				aboutCard("03 · Privacy", "Sealed and temporary", "Optional passwords are stored as salted PBKDF2-SHA256 hashes. Expired and protected gifts are excluded from public listings and search. Accounts use server-side sessions with HttpOnly cookies."),
			}}),
			elements.Div(constellation.WebComponent{Class: "paper-card about-callout", Children: []any{
				elements.Span(constellation.WebComponent{Class: "stamp stamp-open", Text: "Built with Constellation"}),
				elements.P(constellation.WebComponent{Text: "Go standard library HTTP routing, PostgreSQL metadata via Constellation's DB package, plain CSS with Tailwind v4 tokens, and the Telegram Bot API."}),
				elements.A(constellation.WebComponent{Class: "btn btn-primary", Attributes: attrs("href", "/upload"), Text: "Wrap a gift now"}),
			}}),
		}})
		return page(a, r, "About · Anesidora", body)
	})
}

func aboutCard(eyebrow, title, text string) string {
	return elements.Div(constellation.WebComponent{Class: "paper-card about-card", Children: []any{
		elements.Span(constellation.WebComponent{Class: "eyebrow", Text: eyebrow}),
		elements.H2(constellation.WebComponent{Text: title}),
		elements.P(constellation.WebComponent{Text: text}),
	}})
}

func loginPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 120, time.Minute, func(r *constellation.Request) string {
		body := elements.Section(constellation.WebComponent{Class: "auth-section", Children: []any{
			elements.Div(constellation.WebComponent{Class: "paper-card auth-card", Children: []any{
				elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "Welcome back"}),
				elements.H1(constellation.WebComponent{Class: "page-title", Text: "Sign in"}),
				elements.P(constellation.WebComponent{Class: "page-lead", Text: "Keep your gifts together on your own shelf."}),
				elements.Div(constellation.WebComponent{Class: "alert alert-error", Attributes: attrs("data-form-error", "", "hidden", "")}),
				elements.Form(constellation.WebComponent{Class: "auth-form", Attributes: attrs("data-auth-form", "", "action", "/api/login", "method", "post"), Children: []any{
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

func registerPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 120, time.Minute, func(r *constellation.Request) string {
		body := elements.Section(constellation.WebComponent{Class: "auth-section", Children: []any{
			elements.Div(constellation.WebComponent{Class: "paper-card auth-card", Children: []any{
				elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "Join the vault"}),
				elements.H1(constellation.WebComponent{Class: "page-title", Text: "Create an account"}),
				elements.P(constellation.WebComponent{Class: "page-lead", Text: "A profile to collect the gifts you send."}),
				elements.Div(constellation.WebComponent{Class: "alert alert-error", Attributes: attrs("data-form-error", "", "hidden", "")}),
				elements.Form(constellation.WebComponent{Class: "auth-form", Attributes: attrs("data-auth-form", "", "action", "/api/register", "method", "post"), Children: []any{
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

func field(id, label, kind string, inputAttrs map[string]string) string {
	if _, ok := inputAttrs["type"]; !ok {
		inputAttrs["type"] = kind
	}
	return elements.Div(constellation.WebComponent{Class: "field", Children: []any{
		elements.Label(constellation.WebComponent{Class: "field-label", Attributes: attrs("for", id), Text: label}),
		elements.Input(constellation.WebComponent{Class: "field-input", Attributes: inputAttrs}),
	}})
}

func notFoundPage(a *app.App, r *constellation.Request, title, message string) string {
	return page(a, r, title+" · Anesidora", elements.Section(constellation.WebComponent{Class: "section-narrow", Children: []any{
		elements.Div(constellation.WebComponent{Class: "empty-state", Children: []any{
			elements.Span(constellation.WebComponent{Class: "empty-mark", Attributes: attrs("aria-hidden", "true"), Text: "✧"}),
			elements.H1(constellation.WebComponent{Class: "page-title", Text: title}),
			elements.P(constellation.WebComponent{Text: message}),
			elements.A(constellation.WebComponent{Class: "btn btn-outline", Attributes: attrs("href", "/"), Text: "Back to the shelf"}),
		}}),
	}}))
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
