package web

import (
	"fmt"
	"html"
	"net/http"
	"strings"
	"time"

	"anesidora-go/src/app"
	"anesidora-go/src/auth"
	"anesidora-go/src/store"

	"github.com/RyannKim327/constellation"
)

func esc(value string) string {
	return html.EscapeString(value)
}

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

func page(a *app.App, r *constellation.Request, title, body string) string {
	user, signedIn := auth.CurrentUser(r, a.DB)
	return fmt.Sprintf(`<div class="site-frame">
  %s
  <main class="site-main">%s</main>
  %s
</div>
<script src="/static/app.js" defer></script>`, header(r, user, signedIn), body, footer(a))
}

func header(r *constellation.Request, user store.User, signedIn bool) string {
	current := (*http.Request)(r).URL.Path
	link := func(href, label string) string {
		active := ""
		if current == href || (href == "/files" && strings.HasPrefix(current, "/gift/")) {
			active = ` aria-current="page" class="nav-link is-active"`
		} else {
			active = ` class="nav-link"`
		}
		return fmt.Sprintf(`<a href="%s"%s>%s</a>`, href, active, label)
	}

	account := `<a class="btn btn-small btn-primary" href="/login">Sign in</a>`
	if signedIn {
		account = fmt.Sprintf(`<a class="account-chip" href="/u/%s"><span class="account-mark">%s</span><span>%s</span></a>
      <form action="/logout" method="post" class="inline-form"><button class="nav-link nav-button" type="submit">Sign out</button></form>`,
			esc(user.Username), esc(initial(user.DisplayName)), esc(user.DisplayName))
	}

	return fmt.Sprintf(`<header class="site-header">
    <div class="header-inner">
      <a class="brand" href="/">
        <img src="/static/logo.svg" alt="" class="brand-seal" width="36" height="36">
        <span class="brand-text"><strong>Anesidora</strong><small>the gift vault</small></span>
      </a>
      <nav class="main-nav" aria-label="Primary">
        %s
        %s
        %s
        %s
      </nav>
      <div class="header-account">%s</div>
    </div>
  </header>`,
		link("/files", "Discover"),
		link("/upload", "Send a gift"),
		link("/about", "About"),
		link("/search", "Search"),
		account)
}

func footer(a *app.App) string {
	storage := "Telegram vault"
	if !a.TG.Ready() {
		storage = "Vault offline"
	}
	return fmt.Sprintf(`<footer class="site-footer">
    <div class="footer-inner">
      <span class="footer-brand">Anesidora <span aria-hidden="true">✦</span> gifts that keep their word</span>
      <span class="footer-meta">Metadata in %s · Bytes in %s</span>
    </div>
  </footer>`, strings.ToUpper(string(a.DB.Dialect)), storage)
}

func giftCard(f store.File) string {
	category := app.FileCategory(f.OriginalName)
	title := f.Name
	if len(title) > 44 {
		title = title[:41] + "…"
	}
	description := strings.TrimSpace(f.Description)
	if len(description) > 110 {
		description = description[:107] + "…"
	}
	if description == "" {
		description = "No note attached."
	}
	secured := ""
	if f.PasswordHash != nil && *f.PasswordHash != "" {
		secured = `<span class="stamp stamp-sealed" title="Password protected">Sealed</span>`
	}
	return fmt.Sprintf(`<a class="gift-card" href="/gift/%s">
      <div class="gift-card-top">
        <span class="file-emblem emblem-%s" aria-hidden="true">%s</span>
        %s
      </div>
      <div class="gift-card-body">
        <h3 class="gift-title">%s</h3>
        <p class="gift-note">%s</p>
      </div>
      <div class="gift-card-foot">
        <span class="gift-meta">%s · %s</span>
        <span class="gift-arrow" aria-hidden="true">→</span>
      </div>
    </a>`,
		esc(f.PublicURL), category, categoryGlyph(category), secured,
		esc(title), esc(description),
		esc(f.UploaderName), app.TimeLeft(f.ExpiresAt))
}

func categoryGlyph(category string) string {
	switch category {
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
	return fmt.Sprintf(`<div class="empty-state">
      <span class="empty-mark" aria-hidden="true">✧</span>
      <h3>%s</h3>
      <p>%s</p>
      %s
    </div>`, esc(title), esc(message), ctaLink(href, label, "btn btn-outline"))
}

func ctaLink(href, label, class string) string {
	return fmt.Sprintf(`<a class="%s" href="%s">%s</a>`, class, esc(href), esc(label))
}
