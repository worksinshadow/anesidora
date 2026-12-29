package web

import (
	"net/http"
	"strings"
	"time"

	"anesidora-go/src/app"
	"anesidora-go/src/auth"
	"anesidora-go/src/store"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

func initial(name string) string {
	runes := []rune(strings.TrimSpace(name))
	if len(runes) == 0 {
		return "A"
	}
	return strings.ToUpper(string(runes[0]))
}

func formatDate(t time.Time) string {
	return t.UTC().Format("Jan 2, 2006 · 15:04 UTC")
}

func attrs(pairs ...string) map[string]string {
	if len(pairs) == 0 {
		return nil
	}
	out := map[string]string{}
	for i := 0; i+1 < len(pairs); i += 2 {
		out[pairs[i]] = pairs[i+1]
	}
	return out
}

func page(a *app.App, r *constellation.Request, title, body string) string {
	user, signedIn := auth.CurrentUser(r, a.DB)
	return elements.Div(constellation.WebComponent{
		Class: "site-frame",
		Children: []any{
			header(r, user, signedIn),
			elements.Main(constellation.WebComponent{Class: "site-main", Children: []any{body}}),
			footer(a),
			elements.Script(constellation.WebComponent{Attributes: attrs("src", "/app.js", "defer", "")}),
		},
	})
}

func header(r *constellation.Request, user store.User, signedIn bool) string {
	current := (*http.Request)(r).URL.Path
	link := func(href, label string) string {
		attributes := attrs("href", href)
		class := "nav-link"
		if current == href || (href == "/files" && strings.HasPrefix(current, "/gift/")) {
			class = "nav-link is-active"
			attributes["aria-current"] = "page"
		}
		return elements.A(constellation.WebComponent{Class: class, Attributes: attributes, Text: label})
	}

	account := elements.A(constellation.WebComponent{
		Class:      "btn btn-small btn-primary",
		Attributes: attrs("href", "/login"),
		Text:       "Sign in",
	})
	if signedIn {
		account = elements.A(constellation.WebComponent{
			Class:      "account-chip",
			Attributes: attrs("href", "/u/"+user.Username),
			Children: []any{
				elements.Span(constellation.WebComponent{Class: "account-mark", Text: initial(user.DisplayName)}),
				elements.Span(constellation.WebComponent{Text: user.DisplayName}),
			},
		}) + elements.Form(constellation.WebComponent{
			Class:      "inline-form",
			Attributes: attrs("action", "/logout", "method", "post"),
			Children: []any{
				elements.Button(constellation.WebComponent{Class: "nav-link nav-button", Attributes: attrs("type", "submit"), Text: "Sign out"}),
			},
		})
	}

	return elements.Header(constellation.WebComponent{
		Class: "site-header",
		Children: []any{
			elements.Div(constellation.WebComponent{
				Class: "header-inner",
				Children: []any{
					elements.A(constellation.WebComponent{
						Class:      "brand",
						Attributes: attrs("href", "/"),
						Children: []any{
							elements.Img(constellation.WebComponent{Class: "brand-seal", Attributes: attrs("src", "/logo.svg", "alt", "", "width", "36", "height", "36")}),
							elements.Span(constellation.WebComponent{
								Class: "brand-text",
								Children: []any{
									elements.Strong(constellation.WebComponent{Text: "Anesidora"}),
									elements.Small(constellation.WebComponent{Text: "the gift vault"}),
								},
							}),
						},
					}),
					elements.Nav(constellation.WebComponent{
						Class:      "main-nav",
						Attributes: attrs("aria-label", "Primary"),
						Children: []any{
							link("/files", "Discover"),
							link("/upload", "Send a gift"),
							link("/about", "About"),
							link("/search", "Search"),
						},
					}),
					elements.Div(constellation.WebComponent{Class: "header-account", Children: []any{account}}),
				},
			}),
		},
	})
}

func footer(a *app.App) string {
	storage := "Telegram vault"
	if !a.TG.Ready() {
		storage = "Vault offline"
	}
	return elements.Footer(constellation.WebComponent{
		Class: "site-footer",
		Children: []any{
			elements.Div(constellation.WebComponent{
				Class: "footer-inner",
				Children: []any{
					elements.Span(constellation.WebComponent{
						Class: "footer-brand",
						Children: []any{
							"Anesidora ",
							elements.Span(constellation.WebComponent{Attributes: attrs("aria-hidden", "true"), Text: "✦"}),
							" gifts that keep their word",
						},
					}),
					elements.Span(constellation.WebComponent{
						Class: "footer-meta",
						Text:  "Metadata in " + strings.ToUpper(string(a.DB.Dialect)) + " · Bytes in " + storage,
					}),
				},
			}),
		},
	})
}

func giftCard(f store.File) string {
	category := "note"
	if !f.IsNote() {
		category = app.FileCategory(f.OriginalName)
	}
	title := f.Name
	if len(title) > 44 {
		title = title[:41] + "…"
	}
	// Cards never preview note bodies: sealed notes stay sealed and open-note
	// bodies are read on the gift page itself.
	description := strings.TrimSpace(f.Description)
	if len(description) > 110 {
		description = description[:107] + "…"
	}
	if description == "" {
		if f.IsNote() {
			description = "A shared note."
		} else {
			description = "No note attached."
		}
	}
	topChildren := []any{
		elements.Span(constellation.WebComponent{Class: "file-emblem emblem-" + category, Attributes: attrs("aria-hidden", "true"), Text: categoryGlyph(category)}),
	}
	if f.PasswordHash != nil && *f.PasswordHash != "" {
		topChildren = append(topChildren, elements.Span(constellation.WebComponent{Class: "stamp stamp-sealed", Attributes: attrs("title", "Password protected"), Text: "Sealed"}))
	}
	return elements.A(constellation.WebComponent{
		Class:      "gift-card",
		Attributes: attrs("href", "/gift/"+f.PublicURL),
		Children: []any{
			elements.Div(constellation.WebComponent{Class: "gift-card-top", Children: topChildren}),
			elements.Div(constellation.WebComponent{
				Class: "gift-card-body",
				Children: []any{
					elements.H3(constellation.WebComponent{Class: "gift-title", Text: title}),
					elements.P(constellation.WebComponent{Class: "gift-note", Text: description}),
				},
			}),
			elements.Div(constellation.WebComponent{
				Class: "gift-card-foot",
				Children: []any{
					elements.Span(constellation.WebComponent{Class: "gift-meta", Text: f.UploaderName + " · " + app.TimeLeft(f.ExpiresAt)}),
					elements.Span(constellation.WebComponent{Class: "gift-arrow", Attributes: attrs("aria-hidden", "true"), Text: "→"}),
				},
			}),
		},
	})
}

func categoryGlyph(category string) string {
	switch category {
	case "note":
		return "✎"
	case "image":
		return "◧"
	case "video":
		return "▶"
	case "audio":
		return "♪"
	case "archive":
		return "▣"
	case "document":
		return "▤"
	case "code":
		return "⌘"
	default:
		return "◇"
	}
}

func emptyState(title, message, href, label string) string {
	return elements.Div(constellation.WebComponent{
		Class: "empty-state",
		Children: []any{
			elements.Span(constellation.WebComponent{Class: "empty-mark", Attributes: attrs("aria-hidden", "true"), Text: "✧"}),
			elements.H3(constellation.WebComponent{Text: title}),
			elements.P(constellation.WebComponent{Text: message}),
			ctaLink(href, label, "btn btn-outline"),
		},
	})
}

func ctaLink(href, label, class string) string {
	return elements.A(constellation.WebComponent{Class: class, Attributes: attrs("href", href), Text: label})
}
