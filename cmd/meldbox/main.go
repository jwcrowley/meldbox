package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gitlab.com/homelab/meldbox/internal/auth"
	"gitlab.com/homelab/meldbox/internal/cleanup"
	"gitlab.com/homelab/meldbox/internal/config"
	meldhttp "gitlab.com/homelab/meldbox/internal/http"
	"gitlab.com/homelab/meldbox/internal/paste"
	"gitlab.com/homelab/meldbox/internal/storage/sqlite"
	"gitlab.com/homelab/meldbox/internal/version"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fatal("load config", err)
	}

	logger := newLogger(cfg)
	store, err := sqlite.Open(cfg.SQLitePath)
	if err != nil {
		fatal("open sqlite", err)
	}
	defer store.Close()

	authn, err := auth.New(auth.Options{
		UIUsername:     cfg.UIUsername,
		UIPasswordHash: cfg.UIPasswordHash,
		SessionSecret:  cfg.SessionSecret,
		SessionTTL:     cfg.SessionTTL,
		CookieSecure:   cfg.CookieSecure,
		APIKeys:        cfg.APIKeys,
	})
	if err != nil {
		fatal("configure auth", err)
	}

	service := paste.NewService(store, paste.Options{
		BaseURL:           cfg.BaseURL,
		MaxPasteBytes:     cfg.MaxPasteBytes,
		DefaultTTL:        cfg.DefaultTTL,
		MaxTTL:            cfg.MaxTTL,
		DefaultVisibility: cfg.DefaultVisibility,
		IDLength:          cfg.IDLength,
		WriteKeyCanDelete: cfg.WriteKeyCanDelete,
	})

	cleaner := cleanup.New(store, logger, cfg.CleanupInterval)
	cleaner.Start()
	defer cleaner.Stop()

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           meldhttp.NewRouter(cfg, logger, authn, service, store),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		logger.Info("meldbox starting", "addr", cfg.Addr, "version", version.Version)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fatal("serve", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	logger.Info("meldbox shutting down")
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "err", err)
		os.Exit(1)
	}
}

func newLogger(cfg config.Config) *slog.Logger {
	level := slog.LevelInfo
	switch cfg.LogLevel {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	opts := &slog.HandlerOptions{Level: level}
	if cfg.LogFormat == "text" {
		return slog.New(slog.NewTextHandler(os.Stdout, opts))
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, opts))
}

func fatal(msg string, err error) {
	slog.Error(msg, "err", err)
	os.Exit(1)
}
