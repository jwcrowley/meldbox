package http

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"gitlab.com/homelab/meldbox/internal/auth"
	"gitlab.com/homelab/meldbox/internal/config"
	"gitlab.com/homelab/meldbox/internal/http/handlers"
	"gitlab.com/homelab/meldbox/internal/http/middleware"
	"gitlab.com/homelab/meldbox/internal/paste"
)

func NewRouter(cfg config.Config, logger *slog.Logger, authn *auth.Auth, service *paste.Service, store paste.Store) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.RealIP)
	r.Use(middleware.RequestID)
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.AccessLog(logger))
	if cfg.RateLimitEnabled {
		r.Use(middleware.RateLimit(cfg.RateLimitRPS))
	}

	h := handlers.New(cfg, logger, authn, service, store)
	r.Get("/healthz", h.Health)
	r.Head("/healthz", h.Health)
	r.Get("/readyz", h.Ready)
	r.Head("/readyz", h.Ready)
	r.Get("/version", h.Version)
	r.Head("/version", h.Version)
	r.Get("/openapi.yaml", h.OpenAPI)
	r.Head("/openapi.yaml", h.OpenAPI)
	if cfg.EnableMetrics {
		r.Handle("/metrics", promhttp.Handler())
	}

	r.Handle("/static/*", h.Static())
	r.Get("/login", h.LoginPage)
	r.Post("/login", h.Login)
	r.Post("/logout", h.RequireUI(h.Logout))
	r.Get("/", h.RequireUI(h.Home))
	r.Post("/pastes", h.RequireUI(h.CreatePasteUI))
	r.Get("/p/{id}", h.RequireReadable(h.PasteDetail))
	r.Post("/p/{id}/delete", h.RequireUI(h.DeletePasteUI))
	r.Get("/partials/pastes", h.RequireUI(h.PasteListPartial))
	r.Get("/raw/{id}", h.RequireReadable(h.Raw))

	r.Route("/api", func(api chi.Router) {
		api.Post("/pastes", h.RequireAPI(auth.RoleWrite, h.CreatePasteAPI))
		api.Get("/pastes", h.RequireAPI(auth.RoleRead, h.ListPastesAPI))
		api.Get("/pastes/{id}", h.RequireAPI(auth.RoleRead, h.GetPasteAPI))
		api.Get("/pastes/{id}/metadata", h.RequireAPI(auth.RoleRead, h.GetPasteMetadataAPI))
		api.Delete("/pastes/{id}", h.DeletePasteAPI)
	})
	return r
}
