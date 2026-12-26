// Command server runs the Smile NOLA API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/itkujo/smile-nola/api/internal/api"
	"github.com/itkujo/smile-nola/api/internal/booth"
	"github.com/itkujo/smile-nola/api/internal/config"
	"github.com/itkujo/smile-nola/api/internal/media"
	"github.com/itkujo/smile-nola/api/internal/notify"
	"github.com/itkujo/smile-nola/api/internal/store"
	"github.com/itkujo/smile-nola/api/internal/vsco"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	db, err := store.Open(cfg.DataDir)
	if err != nil {
		return err
	}
	defer db.Close()
	ids, err := vsco.LoadConfig(cfg.VscoConfigPath)
	if err != nil {
		return err
	}
	if cfg.VscoEnabled && cfg.VscoKey == "" {
		slog.Warn("VSCO_ENABLED is on but VSCO_API_KEY is not set; pushes will fail")
	}
	base := cfg.SitePublicURL
	if base == "" {
		base = "https://smilenola.com"
	}
	client := &http.Client{Timeout: time.Minute}
	syncer := &booth.Syncer{Store: db, Booth: cfg.Booth, Target: cfg.BoothTarget, Token: cfg.BoothToken, Interval: cfg.BoothInterval, HTTP: client}
	srv := &api.Server{
		Config: cfg, Store: db, Booth: syncer, HTTP: client,
		Thumbs: media.Thumbs{Dir: filepath.Join(cfg.DataDir, "uploads", "portfolio")},
		Mail:   &notify.Mailer{APIKey: cfg.ResendKey, From: cfg.ResendFrom, To: cfg.NotifyEmail, HTTP: client},
		Vsco: &vsco.Pusher{Enabled: cfg.VscoEnabled, SiteBase: base, Store: db, Config: ids,
			Client: &vsco.Client{Key: cfg.VscoKey, Base: cfg.VscoBase, HTTP: client, Retries: 5, Backoff: 500 * time.Millisecond}},
	}
	go syncer.Loop(ctx)

	server := &http.Server{Addr: cfg.Addr, Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: time.Minute, IdleTimeout: 2 * time.Minute}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	slog.Info("listening", "addr", cfg.Addr, "data", cfg.DataDir, "booth", cfg.Booth)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	slog.Info("stopping")
	grace, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(grace); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	done := make(chan struct{})
	go func() { srv.Wait(); close(done) }()
	select {
	case <-done:
	case <-grace.Done():
		slog.Warn("stopped with emails or VSCO pushes still running")
	}
	return nil
}
