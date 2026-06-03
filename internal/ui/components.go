package ui

import (
	"context"
	"fmt"
	"html"
	"io"
	"strings"
	"time"

	"github.com/a-h/templ"

	"gitlab.com/homelab/meldbox/internal/paste"
)

type Component = templ.Component

func Login(csrf, message string) Component {
	return layout("Login", func(w io.Writer) {
		fmt.Fprint(w, `<main class="min-h-screen grid place-items-center px-4"><section class="w-full max-w-sm panel p-6">`)
		fmt.Fprint(w, `<div class="mb-6"><div class="brandmark">M</div><h1 class="mt-4 text-2xl font-semibold text-zinc-50">Meldbox</h1><p class="mt-2 text-sm text-zinc-400">Shared paste buffer for trusted operators.</p></div>`)
		if message != "" {
			fmt.Fprintf(w, `<p class="mb-4 rounded-md border border-red-500/40 bg-red-500/10 px-3 py-2 text-sm text-red-200">%s</p>`, esc(message))
		}
		fmt.Fprint(w, `<form method="post" action="/login" class="space-y-4">`)
		hidden(w, "csrf_token", csrf)
		field(w, "username", "Username", "text", "admin")
		field(w, "password", "Password", "password", "")
		fmt.Fprint(w, `<button class="btn-primary w-full" type="submit">Sign in</button></form></section></main>`)
	})
}

func Home(csrf string, pastes []paste.Paste, message string) Component {
	return layout("Meldbox", func(w io.Writer) {
		header(w, csrf)
		fmt.Fprint(w, `<main class="mx-auto grid w-full max-w-7xl gap-6 px-4 py-6 lg:grid-cols-[minmax(0,1fr)_420px]">`)
		fmt.Fprint(w, `<section class="min-w-0"><div class="mb-4 flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between"><div><h1 class="text-2xl font-semibold text-zinc-50">Shared buffer</h1><p class="mt-1 text-sm text-zinc-400">Recent snippets, commands, notes, logs, and config fragments.</p></div><input class="input sm:w-72" name="q" placeholder="Search pastes" hx-get="/partials/pastes" hx-target="#paste-list" hx-trigger="input changed delay:250ms"/></div>`)
		if message != "" {
			fmt.Fprintf(w, `<p class="mb-4 rounded-md border border-amber-500/40 bg-amber-500/10 px-3 py-2 text-sm text-amber-100">%s</p>`, esc(message))
		}
		fmt.Fprint(w, `<div id="paste-list">`)
		renderInner(w, PasteList(pastes))
		fmt.Fprint(w, `</div></section>`)
		fmt.Fprint(w, `<aside class="panel h-fit p-4 lg:sticky lg:top-4">`)
		pasteForm(w, csrf)
		fmt.Fprint(w, `</aside></main>`)
	})
}

func Created(resp paste.Response, pastes []paste.Paste) Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		fmt.Fprintf(w, `<div class="mb-4 rounded-md border border-emerald-500/40 bg-emerald-500/10 px-3 py-2 text-sm text-emerald-100">Created <a class="link" href="/p/%s">%s</a>. Raw URL copied from the detail page.</div>`, esc(resp.Paste.ID), esc(resp.Paste.ID))
		return PasteList(pastes).Render(ctx, w)
	})
}

func PasteList(pastes []paste.Paste) Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if len(pastes) == 0 {
			fmt.Fprint(w, `<div class="panel p-8 text-center text-sm text-zinc-400">No pastes yet.</div>`)
			return nil
		}
		fmt.Fprint(w, `<div class="overflow-hidden rounded-lg border border-zinc-800 bg-zinc-950/60">`)
		for _, p := range pastes {
			fmt.Fprintf(w, `<a class="row group" href="/p/%s">`, esc(p.ID))
			fmt.Fprint(w, `<div class="min-w-0 flex-1">`)
			fmt.Fprintf(w, `<div class="truncate text-sm font-medium text-zinc-100">%s</div>`, esc(displayTitle(p)))
			fmt.Fprintf(w, `<div class="mt-1 flex flex-wrap gap-2 text-xs text-zinc-500"><span>%s</span><span>%s</span><span>%s</span></div>`, esc(p.ID), esc(sizeLabel(p.BodySize)), esc(timeAgo(p.CreatedAt)))
			fmt.Fprint(w, `</div>`)
			fmt.Fprintf(w, `<span class="shrink-0 rounded border border-zinc-800 px-2 py-1 text-xs text-zinc-400">%s</span>`, esc(string(p.Visibility)))
			fmt.Fprint(w, `</a>`)
		}
		fmt.Fprint(w, `</div>`)
		return nil
	})
}

func Detail(csrf string, resp paste.Response) Component {
	p := resp.Paste
	return layout(displayTitle(p), func(w io.Writer) {
		header(w, csrf)
		fmt.Fprint(w, `<main class="mx-auto w-full max-w-6xl px-4 py-6">`)
		fmt.Fprint(w, `<div class="mb-4 flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">`)
		fmt.Fprintf(w, `<div class="min-w-0"><h1 class="truncate text-2xl font-semibold text-zinc-50">%s</h1><div class="mt-2 flex flex-wrap gap-2 text-xs text-zinc-500"><span>%s</span><span>%s</span><span>%s</span><span>%s</span></div></div>`, esc(displayTitle(p)), esc(p.ID), esc(sizeLabel(p.BodySize)), esc(string(p.Visibility)), esc(expiryLabel(p)))
		fmt.Fprint(w, `<div class="flex flex-wrap gap-2">`)
		fmt.Fprintf(w, `<a class="btn-secondary" href="%s">Raw</a>`, esc(resp.RawURL))
		fmt.Fprintf(w, `<button class="btn-secondary" x-data="{done:false}" @click="navigator.clipboard.writeText('%s'); done=true; setTimeout(()=>done=false,1200)" x-text="done ? 'Copied' : 'Copy URL'"></button>`, esc(resp.RawURL))
		fmt.Fprint(w, `<form method="post" action="/p/`+esc(p.ID)+`/delete" onsubmit="return confirm('Delete this paste?')">`)
		hidden(w, "csrf_token", csrf)
		fmt.Fprint(w, `<button class="btn-danger" type="submit">Delete</button></form></div></div>`)
		fmt.Fprint(w, `<section class="panel overflow-hidden"><pre class="paste-body"><code>`)
		fmt.Fprint(w, esc(p.Body))
		fmt.Fprint(w, `</code></pre></section></main>`)
	})
}

func layout(title string, body func(io.Writer)) Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		fmt.Fprintf(w, `<!doctype html><html lang="en" class="dark"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>%s</title><link rel="stylesheet" href="/static/css/app.css"><script defer src="/static/vendor/htmx.min.js"></script><script defer src="/static/vendor/alpine.min.js"></script></head><body class="min-h-screen bg-zinc-950 text-zinc-100 antialiased">`, esc(title))
		body(w)
		fmt.Fprint(w, `</body></html>`)
		return nil
	})
}

func header(w io.Writer, csrf string) {
	fmt.Fprint(w, `<header class="border-b border-zinc-900 bg-zinc-950/90"><div class="mx-auto flex max-w-7xl items-center justify-between px-4 py-3"><a href="/" class="flex items-center gap-3"><div class="brandmark small">M</div><span class="font-semibold text-zinc-100">Meldbox</span></a><form method="post" action="/logout">`)
	hidden(w, "csrf_token", csrf)
	fmt.Fprint(w, `<button class="btn-secondary" type="submit">Sign out</button></form></div></header>`)
}

func pasteForm(w io.Writer, csrf string) {
	fmt.Fprint(w, `<h2 class="text-base font-semibold text-zinc-100">New paste</h2><form class="mt-4 space-y-3" method="post" action="/pastes" hx-post="/pastes" hx-target="#paste-list" hx-swap="innerHTML">`)
	hidden(w, "csrf_token", csrf)
	fmt.Fprint(w, `<input class="input" name="title" placeholder="Title or filename">`)
	fmt.Fprint(w, `<div class="grid grid-cols-2 gap-3"><input class="input" name="language" placeholder="Language"><input class="input" name="ttl" placeholder="TTL, e.g. 24h"></div>`)
	fmt.Fprint(w, `<select class="input" name="visibility"><option value="private">Private</option><option value="unlisted">Unlisted</option><option value="shared">Shared</option></select>`)
	fmt.Fprint(w, `<textarea class="textarea" name="body" rows="14" placeholder="Paste text here"></textarea>`)
	fmt.Fprint(w, `<label class="flex items-center gap-2 text-sm text-zinc-400"><input class="accent-cyan-400" type="checkbox" name="burn_after_read">Burn after read</label>`)
	fmt.Fprint(w, `<button class="btn-primary w-full" type="submit">Create paste</button></form>`)
}

func field(w io.Writer, name, label, typ, placeholder string) {
	fmt.Fprintf(w, `<label class="block text-sm text-zinc-300">%s<input class="input mt-1" name="%s" type="%s" placeholder="%s" autocomplete="off"></label>`, esc(label), esc(name), esc(typ), esc(placeholder))
}

func hidden(w io.Writer, name, value string) {
	fmt.Fprintf(w, `<input type="hidden" name="%s" value="%s">`, esc(name), esc(value))
}

func renderInner(w io.Writer, c Component) {
	_ = c.Render(context.Background(), w)
}

func esc(value string) string {
	return html.EscapeString(value)
}

func displayTitle(p paste.Paste) string {
	for _, value := range []string{p.Title, p.Filename} {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return p.ID
}

func sizeLabel(size int64) string {
	if size < 1024 {
		return fmt.Sprintf("%d B", size)
	}
	return fmt.Sprintf("%.1f KiB", float64(size)/1024)
}

func timeAgo(t time.Time) string {
	d := time.Since(t)
	if d < time.Minute {
		return "just now"
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	}
	return t.Format("Jan 2")
}

func expiryLabel(p paste.Paste) string {
	if p.ExpiresAt == nil {
		return "no expiry"
	}
	if time.Now().After(*p.ExpiresAt) {
		return "expired"
	}
	return "expires " + time.Until(*p.ExpiresAt).Round(time.Minute).String()
}
