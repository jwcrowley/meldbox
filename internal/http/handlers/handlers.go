package handlers

import (
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"gitlab.com/homelab/meldbox/internal/auth"
	"gitlab.com/homelab/meldbox/internal/config"
	"gitlab.com/homelab/meldbox/internal/paste"
	"gitlab.com/homelab/meldbox/internal/ui"
	"gitlab.com/homelab/meldbox/internal/version"
)

//go:embed openapi/meldbox.yaml
var openapiSpec embed.FS

//go:embed static
var staticAssets embed.FS

var errInvalidTTL = errors.New("invalid ttl")

type Handler struct {
	cfg     config.Config
	logger  *slog.Logger
	authn   *auth.Auth
	service *paste.Service
	store   paste.Store
}

func New(cfg config.Config, logger *slog.Logger, authn *auth.Auth, service *paste.Service, store paste.Store) *Handler {
	return &Handler{cfg: cfg, logger: logger, authn: authn, service: service, store: store}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	if err := h.store.Health(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (h *Handler) Version(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"version": version.Version, "commit": version.Commit, "date": version.Date})
}

func (h *Handler) OpenAPI(w http.ResponseWriter, r *http.Request) {
	spec, err := openapiSpec.ReadFile("openapi/meldbox.yaml")
	if err != nil {
		http.Error(w, "openapi spec unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	_, _ = w.Write(spec)
}

func (h *Handler) RequireUI(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := h.authn.SessionPrincipal(r); !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func (h *Handler) RequireAPI(role auth.Role, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := h.authn.APIPrincipal(r)
		if !ok || !auth.HasRole(p, role) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		next(w, r)
	}
}

func (h *Handler) Static() http.Handler {
	staticRoot, err := fs.Sub(staticAssets, "static")
	if err != nil {
		return http.NotFoundHandler()
	}
	return http.StripPrefix("/static/", http.FileServer(http.FS(staticRoot)))
}

func (h *Handler) RequireReadable(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := h.authn.SessionPrincipal(r); ok {
			next(w, r)
			return
		}
		if p, ok := h.authn.APIPrincipal(r); ok && auth.HasRole(p, auth.RoleRead) {
			next(w, r)
			return
		}
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

func (h *Handler) LoginPage(w http.ResponseWriter, r *http.Request) {
	token := auth.EnsureCSRF(w, r, h.cfg.CookieSecure)
	render(w, r, ui.Login(token, ""))
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if !auth.CheckCSRF(r) {
		http.Error(w, "bad csrf token", http.StatusForbidden)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	if !h.authn.CheckLogin(r.FormValue("username"), r.FormValue("password")) {
		token := auth.EnsureCSRF(w, r, h.cfg.CookieSecure)
		render(w, r, ui.Login(token, "Invalid username or password"))
		return
	}
	if err := h.authn.SetSession(w, r.FormValue("username")); err != nil {
		http.Error(w, "session failed", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if !auth.CheckCSRF(r) {
		http.Error(w, "bad csrf token", http.StatusForbidden)
		return
	}
	h.authn.ClearSession(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	token := auth.EnsureCSRF(w, r, h.cfg.CookieSecure)
	page, err := h.service.List(r.Context(), paste.ListQuery{Limit: 25})
	if err != nil {
		http.Error(w, "list failed", http.StatusInternalServerError)
		return
	}
	render(w, r, ui.Home(token, page.Pastes, ""))
}

func (h *Handler) PasteListPartial(w http.ResponseWriter, r *http.Request) {
	page, err := h.service.List(r.Context(), paste.ListQuery{Limit: 25, Query: r.URL.Query().Get("q")})
	if err != nil {
		http.Error(w, "list failed", http.StatusInternalServerError)
		return
	}
	render(w, r, ui.PasteList(page.Pastes))
}

func (h *Handler) CreatePasteUI(w http.ResponseWriter, r *http.Request) {
	if !auth.CheckCSRF(r) {
		http.Error(w, "bad csrf token", http.StatusForbidden)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	ttl, err := parseTTL(r.FormValue("ttl"))
	if err != nil {
		token := auth.EnsureCSRF(w, r, h.cfg.CookieSecure)
		page, _ := h.service.List(r.Context(), paste.ListQuery{Limit: 25})
		render(w, r, ui.Home(token, page.Pastes, err.Error()))
		return
	}
	resp, err := h.service.Create(r.Context(), paste.CreatePaste{
		Title:         r.FormValue("title"),
		Filename:      r.FormValue("filename"),
		Language:      r.FormValue("language"),
		ContentType:   r.FormValue("content_type"),
		Visibility:    paste.Visibility(r.FormValue("visibility")),
		Body:          r.FormValue("body"),
		TTL:           ttl,
		BurnAfterRead: r.FormValue("burn_after_read") == "on",
	})
	if err != nil {
		token := auth.EnsureCSRF(w, r, h.cfg.CookieSecure)
		page, _ := h.service.List(r.Context(), paste.ListQuery{Limit: 25})
		render(w, r, ui.Home(token, page.Pastes, err.Error()))
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		page, _ := h.service.List(r.Context(), paste.ListQuery{Limit: 25})
		render(w, r, ui.Created(resp, page.Pastes))
		return
	}
	http.Redirect(w, r, "/p/"+resp.Paste.ID, http.StatusSeeOther)
}

func (h *Handler) PasteDetail(w http.ResponseWriter, r *http.Request) {
	p, err := h.service.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		notFound(w)
		return
	}
	token := auth.EnsureCSRF(w, r, h.cfg.CookieSecure)
	render(w, r, ui.Detail(token, h.service.ResponseFor(p)))
}

func (h *Handler) DeletePasteUI(w http.ResponseWriter, r *http.Request) {
	if !auth.CheckCSRF(r) {
		http.Error(w, "bad csrf token", http.StatusForbidden)
		return
	}
	if err := h.service.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		notFound(w)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) Raw(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	p, err := h.service.Get(r.Context(), id)
	if err != nil {
		notFound(w)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", "inline")
	_, _ = io.WriteString(w, p.Body)
	_, _ = h.service.MarkRead(r.Context(), id)
}

func (h *Handler) CreatePasteAPI(w http.ResponseWriter, r *http.Request) {
	body, input, err := h.readCreateInput(r)
	if err != nil {
		writeJSON(w, statusForError(err), map[string]string{"error": err.Error()})
		return
	}
	input.Body = body
	resp, err := h.service.Create(r.Context(), input)
	if err != nil {
		writeJSON(w, statusForError(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (h *Handler) ListPastesAPI(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, err := h.service.List(r.Context(), paste.ListQuery{Limit: limit, Query: r.URL.Query().Get("q"), Visibility: r.URL.Query().Get("visibility"), Cursor: r.URL.Query().Get("cursor")})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "list failed"})
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (h *Handler) GetPasteAPI(w http.ResponseWriter, r *http.Request) {
	p, err := h.service.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		notFoundJSON(w)
		return
	}
	writeJSON(w, http.StatusOK, h.service.ResponseFor(p))
}

func (h *Handler) GetPasteMetadataAPI(w http.ResponseWriter, r *http.Request) {
	p, err := h.service.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		notFoundJSON(w)
		return
	}
	p.Body = ""
	writeJSON(w, http.StatusOK, h.service.ResponseFor(p))
}

func (h *Handler) DeletePasteAPI(w http.ResponseWriter, r *http.Request) {
	p, ok := h.authn.APIPrincipal(r)
	if !ok || !(auth.HasRole(p, auth.RoleAdmin) || (h.cfg.WriteKeyCanDelete && p.Role == auth.RoleWrite)) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	if err := h.service.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		notFoundJSON(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type jsonCreate struct {
	Title         string           `json:"title"`
	Filename      string           `json:"filename"`
	Language      string           `json:"language"`
	ContentType   string           `json:"content_type"`
	Visibility    paste.Visibility `json:"visibility"`
	Body          string           `json:"body"`
	TTL           string           `json:"ttl"`
	BurnAfterRead bool             `json:"burn_after_read"`
}

func (h *Handler) readCreateInput(r *http.Request) (string, paste.CreatePaste, error) {
	var in paste.CreatePaste
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		var payload jsonCreate
		if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, h.cfg.MaxPasteBytes+4096)).Decode(&payload); err != nil {
			return "", in, err
		}
		ttl, err := parseTTL(payload.TTL)
		if err != nil {
			return "", in, err
		}
		in = paste.CreatePaste{Title: payload.Title, Filename: payload.Filename, Language: payload.Language, ContentType: payload.ContentType, Visibility: payload.Visibility, TTL: ttl, BurnAfterRead: payload.BurnAfterRead}
		return payload.Body, in, nil
	}
	limited := http.MaxBytesReader(nil, r.Body, h.cfg.MaxPasteBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", in, err
	}
	ttl, err := parseTTL(firstNonEmpty(r.URL.Query().Get("ttl"), r.Header.Get("X-Meldbox-TTL")))
	if err != nil {
		return "", in, err
	}
	in = paste.CreatePaste{
		Title:         firstNonEmpty(r.URL.Query().Get("title"), r.Header.Get("X-Meldbox-Title")),
		Filename:      firstNonEmpty(r.URL.Query().Get("filename"), r.Header.Get("X-Meldbox-Filename")),
		Language:      firstNonEmpty(r.URL.Query().Get("language"), r.Header.Get("X-Meldbox-Language")),
		ContentType:   firstNonEmpty(r.URL.Query().Get("content_type"), r.Header.Get("X-Meldbox-Content-Type")),
		Visibility:    paste.Visibility(firstNonEmpty(r.URL.Query().Get("visibility"), r.Header.Get("X-Meldbox-Visibility"))),
		TTL:           ttl,
		BurnAfterRead: firstNonEmpty(r.URL.Query().Get("burn_after_read"), r.Header.Get("X-Meldbox-Burn-After-Read")) == "true",
	}
	return string(data), in, nil
}

func parseTTL(raw string) (time.Duration, error) {
	if raw == "" || raw == "0" {
		return 0, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%w %q", errInvalidTTL, raw)
	}
	if d < 0 {
		return 0, fmt.Errorf("%w %q", errInvalidTTL, raw)
	}
	return d, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func statusForError(err error) int {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		return http.StatusRequestEntityTooLarge
	}
	if errors.Is(err, errInvalidTTL) || errors.Is(err, paste.ErrEmpty) || errors.Is(err, paste.ErrBadTTL) || errors.Is(err, paste.ErrBadVisible) {
		return http.StatusBadRequest
	}
	if errors.Is(err, paste.ErrTooLarge) {
		return http.StatusRequestEntityTooLarge
	}
	return http.StatusInternalServerError
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func render(w http.ResponseWriter, r *http.Request, component ui.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := component.Render(r.Context(), w); err != nil {
		http.Error(w, "render failed", http.StatusInternalServerError)
	}
}

func notFound(w http.ResponseWriter) {
	http.Error(w, "not found", http.StatusNotFound)
}

func notFoundJSON(w http.ResponseWriter) {
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
}

func _sqlErrNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

func _fmt(v any) string {
	return fmt.Sprint(v)
}
