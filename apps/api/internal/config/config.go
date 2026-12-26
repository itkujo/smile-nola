// Package config reads the environment once, at start.
package config

import (
	"cmp"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config is everything set from outside.
type Config struct {
	Addr, DataDir                      string
	SecureCookies                      bool
	AdminPassword, SessionSecret       string
	NotifyEmail, ResendKey, ResendFrom string
	SitePublicURL                      string
	PlacesKey                          string
	VscoEnabled                        bool
	VscoKey, VscoBase, VscoConfigPath  string
	Booth                              bool
	BoothTarget, BoothToken            string
	BoothInterval                      time.Duration
}

func env(key string) string { return strings.TrimSpace(os.Getenv(key)) }

func on(key string) bool {
	switch strings.ToLower(env(key)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// Load reads the environment.
func Load() Config {
	interval := 30_000
	if n, err := strconv.Atoi(env("BOOTH_SYNC_INTERVAL_MS")); err == nil && n >= 0 {
		interval = n
	}
	return Config{
		Addr:           cmp.Or(env("API_ADDR"), ":8080"),
		DataDir:        cmp.Or(env("SMILE_NOLA_DB_DIR"), filepath.Join("..", "..", "data")),
		SecureCookies:  env("APP_ENV") == "production",
		AdminPassword:  os.Getenv("ADMIN_PASSWORD"),
		SessionSecret:  os.Getenv("ADMIN_SESSION_SECRET"),
		NotifyEmail:    env("NOTIFY_EMAIL"),
		ResendKey:      env("RESEND_API_KEY"),
		ResendFrom:     cmp.Or(env("RESEND_FROM"), "Smile NOLA <onboarding@resend.dev>"),
		SitePublicURL:  strings.TrimRight(env("SITE_PUBLIC_URL"), "/"),
		PlacesKey:      env("GOOGLE_PLACES_API_KEY"),
		VscoEnabled:    on("VSCO_ENABLED"),
		VscoKey:        env("VSCO_API_KEY"),
		VscoBase:       cmp.Or(env("VSCO_API_BASE"), "https://workspace.vsco.co/api/v2"),
		VscoConfigPath: env("VSCO_CONFIG_PATH"),
		Booth:          strings.EqualFold(env("SMILE_NOLA_MODE"), "booth"),
		BoothTarget:    strings.TrimRight(env("BOOTH_PROD_API_URL"), "/"),
		BoothToken:     env("BOOTH_PROD_API_TOKEN"),
		BoothInterval:  time.Duration(interval) * time.Millisecond,
	}
}
