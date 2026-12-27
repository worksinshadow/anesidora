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
)

func pathValue(r *constellation.Request, key string) string {
	return (*http.Request)(r).PathValue(key)
}

func throttleWeb(a *app.App, max int, window time.Duration, next constellation.HandlerWeb) constellation.HandlerWeb {
	return func(r *constellation.Request) string {
		if !a.Limiter.Allow("web:"+app.ClientIP((*http.Request)(r)), max, window) {
			return page(a, r, "Slow down", `<section class="section-narrow"><div class="empty-state"><span class="empty-mark">✧</span><h3>Too many requests</h3><p>Take a breath and try again in a moment.</p></div></section>`)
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
		cards := ""
		if len(files) > 0 {
			for _, f := range files {
				cards += giftCard(f)
			}
		} else {
			cards = emptyState("No gifts on the shelf yet", "Be the first to wrap a file and share a link.", "/upload", "Send the first gift")
		}

		body := fmt.Sprintf(`<section class="hero">
      <div class="hero-copy">
        <span class="eyebrow">A quieter way to share</span>
        <h1 class="hero-title">Files, wrapped as <em>gifts.</em></h1>
        <p class="hero-lead">Give every file a name, a note, and a promise. Anesidora keeps the bytes in a Telegram vault and hands out a single link that can be sealed with a password or set to fade with time.</p>
        <div class="hero-actions">
          %s
          %s
        </div>
        <p class="hero-footnote">No account required · Up to %s per gift</p>
      </div>
      <div class="hero-art" aria-hidden="true">
        <div class="parcel">
          <div class="parcel-ribbon parcel-ribbon-v"></div>
          <div class="parcel-ribbon parcel-ribbon-h"></div>
          <div class="parcel-seal">A</div>
          <div class="parcel-label">
            <small>ANESIDORA · GIFT No. 001</small>
            <strong>project-notes.pdf</strong>
            <span>Sealed with care · 24 hours</span>
          </div>
        </div>
      </div>
    </section>

    <section class="section">
      <div class="section-head">
        <div>
          <span class="eyebrow">From the shelf</span>
          <h2 class="section-title">Popular gifts</h2>
        </div>
        <a class="text-link" href="/files">Browse all gifts →</a>
      </div>
      <div class="gift-grid">%s</div>
    </section>

    <section class="section">
      <div class="promise-strip">
        <div class="promise"><span class="promise-num">01</span><h3>Name &amp; note</h3><p>Every file arrives with a title and a short message, never a bare attachment.</p></div>
        <div class="promise"><span class="promise-num">02</span><h3>Seal &amp; expiry</h3><p>Add a password or let the link expire after an hour, a day, a week, or a month.</p></div>
        <div class="promise"><span class="promise-num">03</span><h3>Kept in Telegram</h3><p>Downloads are proxied from the Telegram vault, so your bot token stays private.</p></div>
      </div>
    </section>`,
			ctaLink("/upload", "Wrap a gift", "btn btn-primary"),
			ctaLink("/about", "How it works", "btn btn-outline"),
			app.FormatBytes(a.Cfg.MaxUpload),
			cards)

		return page(a, r, "Anesidora · Files, wrapped as gifts", body)
	})
}

func uploadPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 120, time.Minute, func(r *constellation.Request) string {
		user, signedIn := auth.CurrentUser(r, a.DB)
		uploaderField := `<div class="field">
          <label class="field-label" for="uploader">Your name <span class="field-optional">optional</span></label>
          <input class="field-input" id="uploader" name="uploader" maxlength="80" placeholder="Anonymous">
        </div>`
		accountNote := "You are sharing as a guest. Sign in to attach gifts to your profile."
		if signedIn {
			uploaderField = `<input type="hidden" name="uploader" value="">`
			accountNote = fmt.Sprintf("Sending as <strong>%s</strong>. This gift will appear on your profile.", esc(user.DisplayName))
		}

		body := fmt.Sprintf(`<section class="section-narrow">
      <span class="eyebrow">The wrapping desk</span>
      <h1 class="page-title">Send a gift.</h1>
      <p class="page-lead">Choose a file, write a note, and decide how long the link should stay open.</p>

      <div class="desk-grid">
        <div class="paper-card desk-form">
          <div id="upload-errors" class="alert alert-error" hidden></div>
          <div id="upload-success" class="alert alert-success" hidden></div>

          <form id="upload-form" action="/api/upload" method="post" enctype="multipart/form-data" autocomplete="off">
            <label class="drop-zone" id="drop-zone" for="file-input">
              <input type="file" id="file-input" name="file" required>
              <span class="drop-icon" aria-hidden="true">✦</span>
              <strong id="file-name-display">Drop a file here, or click to browse</strong>
              <small id="file-size-display">Maximum %s · stored in the Telegram vault</small>
            </label>

            <div class="field-grid">
              <div class="field">
                <label class="field-label" for="name">Gift title <span class="field-req">*</span></label>
                <input class="field-input" id="name" name="name" maxlength="255" required placeholder="Project proposal">
              </div>
              <div class="field">
                <label class="field-label" for="expiration">Link lifetime</label>
                <select class="field-input" id="expiration" name="expiration">
                  <option value="1h">1 hour</option>
                  <option value="24h" selected>24 hours</option>
                  <option value="7d">7 days</option>
                  <option value="30d">30 days</option>
                  <option value="lifetime">Never expires</option>
                  <option value="custom">Custom hours…</option>
                </select>
              </div>
            </div>

            <div class="field" id="custom-hours-field" hidden>
              <label class="field-label" for="custom_hours">Hours until expiry (1–8760)</label>
              <input class="field-input" id="custom_hours" name="custom_hours" type="number" min="1" max="8760" placeholder="48">
            </div>

            <div class="field">
              <label class="field-label" for="description">A note for the recipient</label>
              <textarea class="field-input" id="description" name="description" rows="3" maxlength="2000" placeholder="What is inside, and why are you sharing it?"></textarea>
            </div>

            <div class="field-grid">
              <div class="field">
                <label class="field-label" for="password">Password <span class="field-optional">optional</span></label>
                <input class="field-input" id="password" name="password" type="password" minlength="4" maxlength="128" placeholder="Seal this gift">
              </div>
              %s
            </div>

            <div id="progress-container" class="progress" hidden>
              <div class="progress-label"><span>Wrapping your gift…</span><span id="progress-percent">0%%</span></div>
              <div class="progress-track"><div class="progress-fill" id="progress-bar"></div></div>
            </div>

            <button class="btn btn-primary btn-block" id="upload-submit" type="submit">Wrap &amp; create link</button>
          </form>
          <p class="form-footnote">%s</p>
        </div>

        <aside class="desk-aside">
          <div class="paper-card aside-card">
            <span class="eyebrow">How it is kept</span>
            <h2 class="aside-title">A small ritual for sharing</h2>
            <ol class="ritual-list">
              <li><strong>Upload</strong><span>Your file travels to the configured Telegram chat and becomes a stored document.</span></li>
              <li><strong>Seal</strong><span>Only metadata lives in the database: title, note, expiry, download count, and a salted password hash.</span></li>
              <li><strong>Deliver</strong><span>Recipients get one link. Downloads stream through this server so the bot token stays hidden.</span></li>
            </ol>
          </div>
          <div class="paper-card aside-card aside-note">
            <span class="stamp stamp-open">Private by default</span>
            <p>Protected and expired gifts never appear in Discover or search results.</p>
          </div>
        </aside>
      </div>
    </section>`,
			app.FormatBytes(a.Cfg.MaxUpload),
			uploaderField,
			accountNote)

		return page(a, r, "Send a gift · Anesidora", body)
	})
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
		uploader := esc(f.UploaderName)
		if f.UserID != nil {
			if user, err := a.DB.UserByID(*f.UserID); err == nil {
				uploader = fmt.Sprintf(`<a class="text-link" href="/u/%s">%s</a>`, esc(user.Username), esc(user.DisplayName))
			}
		}

		if secured {
			body := fmt.Sprintf(`<section class="section-narrow">
        <div class="paper-card gift-shell">
          <div class="gate" id="gift-gate">
            <span class="seal-large" aria-hidden="true">A</span>
            <span class="eyebrow">Sealed gift</span>
            <h1 class="page-title">A password keeps this one.</h1>
            <p class="page-lead">%s · %s</p>
            <div id="unlock-error" class="alert alert-error" hidden></div>
            <form id="unlock-form" class="unlock-form" data-gift-id="%s">
              <input class="field-input" id="unlock-password" name="password" type="password" required placeholder="Enter the password" autocomplete="current-password">
              <button class="btn btn-primary" type="submit">Open gift</button>
            </form>
          </div>
          <div id="gift-details" hidden></div>
          <input type="hidden" id="gift-context" data-gift-id="%s" data-name="%s" data-file="%s" data-description="%s" data-uploader="%s" data-expiration="%s" data-downloads="%d" data-size="%s" data-category="%s" data-created="%s" data-secured="true">
        </div>
      </section>`,
				esc(f.Name), app.TimeLeft(f.ExpiresAt), esc(f.PublicURL),
				esc(f.PublicURL), esc(f.Name), esc(f.OriginalName), esc(f.Description), esc(f.UploaderName),
				formattedExpiry(f.ExpiresAt), f.Downloads, app.FormatBytes(f.SizeBytes), category, formatDate(f.CreatedAt))
			return page(a, r, "Sealed gift · Anesidora", body)
		}

		body := fmt.Sprintf(`<section class="section-narrow">
        <div class="paper-card gift-shell">
          %s
          <input type="hidden" id="gift-context" data-gift-id="%s" data-name="%s" data-file="%s" data-description="%s" data-uploader="%s" data-expiration="%s" data-downloads="%d" data-size="%s" data-category="%s" data-created="%s" data-secured="false">
        </div>
      </section>`,
			giftDetailsMarkup(f, category, uploader, true),
			esc(f.PublicURL), esc(f.Name), esc(f.OriginalName), esc(f.Description), esc(f.UploaderName),
			formattedExpiry(f.ExpiresAt), f.Downloads, app.FormatBytes(f.SizeBytes), category, formatDate(f.CreatedAt))

		return page(a, r, esc(f.Name)+" · Anesidora", body)
	})
}

func giftDetailsMarkup(f store.File, category, uploader string, includeHeader bool) string {
	header := ""
	if includeHeader {
		header = fmt.Sprintf(`<div class="gift-head">
        <span class="file-emblem emblem-large emblem-%s" aria-hidden="true">%s</span>
        <div class="gift-head-text">
          <span class="eyebrow">%s gift</span>
          <h1 class="gift-title-large">%s</h1>
          <p class="gift-sub">%s · %s</p>
        </div>
      </div>`, category, categoryGlyph(category), strings.ToUpper(category), esc(f.Name), esc(f.OriginalName), app.FormatBytes(f.SizeBytes))
	}
	description := strings.TrimSpace(f.Description)
	if description == "" {
		description = "The sender left no note."
	}
	status := `<span class="stamp stamp-open">Open link</span>`
	if f.PasswordHash != nil && *f.PasswordHash != "" {
		status = `<span class="stamp stamp-sealed">Unsealed</span>`
	}
	return fmt.Sprintf(`%s
      <div class="gift-detail-body">
        <div class="gift-note-box">
          <span class="eyebrow">Note from the sender</span>
          <p>%s</p>
          <p class="gift-by">Shared by %s</p>
        </div>
        <div class="gift-facts">
          <div><span>Expires</span><strong>%s</strong></div>
          <div><span>Downloads</span><strong id="gift-downloads">%d</strong></div>
          <div><span>Shared on</span><strong>%s</strong></div>
          <div><span>Status</span><strong>%s</strong></div>
        </div>
        <div class="gift-actions">
          <button class="btn btn-primary" id="download-btn" type="button">Download gift</button>
          <button class="btn btn-outline" id="copy-btn" type="button">Copy link</button>
          <a class="btn btn-quiet" href="/upload">Send your own</a>
        </div>
        <div id="gift-action-message" class="alert" hidden></div>
      </div>`, header, esc(description), uploader, formattedExpiry(f.ExpiresAt), f.Downloads, formatDate(f.CreatedAt), status)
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
		grid := ""
		if len(files) > 0 {
			for _, f := range files {
				grid += giftCard(f)
			}
		} else {
			grid = emptyState("The shelf is empty", "Public, unexpired gifts will appear here.", "/upload", "Wrap a gift")
		}
		body := fmt.Sprintf(`<section class="section">
      <div class="section-head">
        <div><span class="eyebrow">Open gifts</span><h1 class="page-title">Discover</h1></div>
        <form class="search-box" action="/search" method="get">
          <input class="field-input" type="search" name="q" placeholder="Search gifts…" aria-label="Search gifts">
          <button class="btn btn-small btn-primary" type="submit">Search</button>
        </form>
      </div>
      <div class="gift-grid">%s</div>
    </section>`, grid)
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
		grid := ""
		if len(files) > 0 {
			for _, f := range files {
				grid += giftCard(f)
			}
		} else {
			grid = emptyState("Nothing matched", "Try a different word, or wrap a new gift yourself.", "/upload", "Wrap a gift")
		}
		heading := "Search gifts"
		if query != "" {
			heading = fmt.Sprintf(`Results for “%s”`, esc(query))
		}
		body := fmt.Sprintf(`<section class="section">
      <span class="eyebrow">Find a gift</span>
      <h1 class="page-title">%s</h1>
      <form class="search-box search-box-standalone" action="/search" method="get">
        <input class="field-input" type="search" name="q" value="%s" placeholder="Search by title or note…" aria-label="Search gifts">
        <button class="btn btn-small btn-primary" type="submit">Search</button>
      </form>
      <div class="gift-grid">%s</div>
    </section>`, heading, esc(query), grid)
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
		grid := ""
		if len(files) > 0 {
			for _, f := range files {
				grid += `<div class="gift-item">` + giftCard(f)
				if isOwner {
					grid += fmt.Sprintf(`<form class="delete-gift" action="/api/file/%s/delete" method="post" data-delete-form><button class="delete-link" type="submit">Remove</button></form>`, esc(f.PublicURL))
				}
				grid += `</div>`
			}
		} else {
			grid = emptyState("No gifts here yet", "When this account shares a file, it will appear on this shelf.", "/upload", "Wrap a gift")
		}
		joined := formatDate(owner.CreatedAt)
		body := fmt.Sprintf(`<section class="section">
        <div class="profile-head">
          <span class="profile-mark">%s</span>
          <div>
            <span class="eyebrow">Gift keeper</span>
            <h1 class="page-title">%s</h1>
            <p class="profile-meta">@%s · joined %s · %d gift%s</p>
          </div>
        </div>
        %s
        <div class="section-head section-head-spaced">
          <h2 class="section-title">%s</h2>
          %s
        </div>
        <div class="gift-grid">%s</div>
      </section>`,
			esc(initial(owner.DisplayName)), esc(owner.DisplayName), esc(owner.Username), joined,
			len(files), plural(len(files)),
			`<div class="profile-rule"></div>`,
			map[bool]string{true: "Your gifts", false: "Shared gifts"}[isOwner],
			ctaLink("/upload", "Wrap a new gift →", "text-link"),
			grid)
		return page(a, r, esc(owner.DisplayName)+" · Anesidora", body)
	})
}

func aboutPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 180, time.Minute, func(r *constellation.Request) string {
		body := `<section class="section-narrow">
      <span class="eyebrow">The idea</span>
      <h1 class="page-title">Sharing, with a little more care.</h1>
      <p class="page-lead">Anesidora was named after the Greek giver of gifts. This Go edition keeps the heart of the original: a file is never just a download link, it is something wrapped, named, and entrusted to someone else.</p>
      <div class="profile-rule"></div>
      <div class="about-grid">
        <div class="paper-card about-card">
          <span class="eyebrow">01 · Presentation</span>
          <h2>Warm paper, pine ink</h2>
          <p>Instead of a neon night sky, this edition uses a warm archival palette — parchment surfaces, deep pine ink, a brass accent, and wax-seal stamps — so a gift feels handled rather than broadcast.</p>
        </div>
        <div class="paper-card about-card">
          <span class="eyebrow">02 · Storage</span>
          <h2>Telegram as the vault</h2>
          <p>File bytes are sent to a Telegram chat via the Bot API and referenced by their <code>file_id</code>. The database keeps only metadata. Downloads stream through this server, so the bot token is never handed to visitors.</p>
        </div>
        <div class="paper-card about-card">
          <span class="eyebrow">03 · Privacy</span>
          <h2>Sealed and temporary</h2>
          <p>Optional passwords are stored as salted PBKDF2-SHA256 hashes. Expired and protected gifts are excluded from public listings and search. Accounts use server-side sessions with HttpOnly cookies.</p>
        </div>
      </div>
      <div class="paper-card about-callout">
        <span class="stamp stamp-open">Built with Constellation</span>
        <p>Go standard library HTTP routing, PostgreSQL metadata via Constellation's DB package, plain CSS with Tailwind v4 tokens, and the Telegram Bot API.</p>
        <a class="btn btn-primary" href="/upload">Wrap a gift now</a>
      </div>
    </section>`
		return page(a, r, "About · Anesidora", body)
	})
}

func loginPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 120, time.Minute, func(r *constellation.Request) string {
		body := `<section class="auth-section">
      <div class="paper-card auth-card">
        <span class="eyebrow">Welcome back</span>
        <h1 class="page-title">Sign in</h1>
        <p class="page-lead">Keep your gifts together on your own shelf.</p>
        <div class="alert alert-error" data-form-error hidden></div>
        <form class="auth-form" data-auth-form action="/api/login" method="post">
          <div class="field"><label class="field-label" for="username">Username</label><input class="field-input" id="username" name="username" required autocomplete="username"></div>
          <div class="field"><label class="field-label" for="password">Password</label><input class="field-input" id="password" name="password" type="password" required autocomplete="current-password"></div>
          <button class="btn btn-primary btn-block" type="submit">Sign in</button>
        </form>
        <p class="auth-switch">New here? <a class="text-link" href="/register">Create an account</a></p>
      </div>
    </section>`
		return page(a, r, "Sign in · Anesidora", body)
	})
}

func registerPage(a *app.App) constellation.HandlerWeb {
	return throttleWeb(a, 120, time.Minute, func(r *constellation.Request) string {
		body := `<section class="auth-section">
      <div class="paper-card auth-card">
        <span class="eyebrow">Join the vault</span>
        <h1 class="page-title">Create an account</h1>
        <p class="page-lead">A profile to collect the gifts you send.</p>
        <div class="alert alert-error" data-form-error hidden></div>
        <form class="auth-form" data-auth-form action="/api/register" method="post">
          <div class="field"><label class="field-label" for="username">Username</label><input class="field-input" id="username" name="username" required minlength="3" maxlength="32" pattern="[A-Za-z0-9_]{3,32}" autocomplete="username" placeholder="3–32 letters, numbers, _"></div>
          <div class="field"><label class="field-label" for="display_name">Display name</label><input class="field-input" id="display_name" name="display_name" maxlength="80" autocomplete="name" placeholder="How your name appears"></div>
          <div class="field"><label class="field-label" for="password">Password</label><input class="field-input" id="password" name="password" type="password" required minlength="8" autocomplete="new-password"></div>
          <div class="field"><label class="field-label" for="password_confirmation">Confirm password</label><input class="field-input" id="password_confirmation" name="password_confirmation" type="password" required minlength="8" autocomplete="new-password"></div>
          <button class="btn btn-primary btn-block" type="submit">Create account</button>
        </form>
        <p class="auth-switch">Already have one? <a class="text-link" href="/login">Sign in</a></p>
      </div>
    </section>`
		return page(a, r, "Create account · Anesidora", body)
	})
}

func notFoundPage(a *app.App, r *constellation.Request, title, message string) string {
	return page(a, r, title+" · Anesidora", fmt.Sprintf(`<section class="section-narrow">
      <div class="empty-state">
        <span class="empty-mark" aria-hidden="true">✧</span>
        <h1 class="page-title">%s</h1>
        <p>%s</p>
        <a class="btn btn-outline" href="/">Back to the shelf</a>
      </div>
    </section>`, esc(title), esc(message)))
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
