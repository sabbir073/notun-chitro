// Package config reads infrastructure-only settings from the environment.
// Everything editorial or third-party (API keys, menus, categories, widgets…)
// lives in the database and is edited from CMS → Settings, never here.
package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Env            string
	HTTPAddr       string
	DatabaseURL    string
	RedisURL       string
	NatsURL        string
	MinioEndpoint  string
	MinioAccessKey string
	MinioSecretKey string
	MinioBucket    string
	MinioUseSSL    bool
	// MasterKey encrypts API keys stored in the settings table (32+ chars).
	MasterKey string
	// Internal URLs used by the worker to revalidate Next.js caches.
	WebInternalURL   string
	RevalidateSecret string
	CookieSecure     bool
	CookieDomain     string
	SeedDemo         bool
	AdminEmail       string
	AdminPassword    string
}

func Load() Config {
	return Config{
		Env:              get("APP_ENV", "development"),
		HTTPAddr:         get("HTTP_ADDR", ":8080"),
		DatabaseURL:      get("DATABASE_URL", "postgres://alokitosokal:alokitosokal@localhost:5432/alokitosokal?sslmode=disable"),
		RedisURL:         get("REDIS_URL", "redis://localhost:6379/0"),
		NatsURL:          get("NATS_URL", "nats://localhost:4222"),
		MinioEndpoint:    get("S3_ENDPOINT", "localhost:8333"),
		MinioAccessKey:   get("S3_ACCESS_KEY", "alokitosokal"),
		MinioSecretKey:   get("S3_SECRET_KEY", "alokitosokal-storage-secret"),
		MinioBucket:      get("S3_BUCKET", "media"),
		MinioUseSSL:      getBool("S3_USE_SSL", false),
		MasterKey:        get("APP_MASTER_KEY", "dev-only-master-key-change-me-0123456789"),
		WebInternalURL:   get("WEB_INTERNAL_URL", "http://localhost:3000"),
		RevalidateSecret: get("REVALIDATE_SECRET", "dev-revalidate-secret"),
		CookieSecure:     getBool("COOKIE_SECURE", false),
		CookieDomain:     get("COOKIE_DOMAIN", ""),
		SeedDemo:         getBool("SEED_DEMO", true),
		AdminEmail:       get("ADMIN_EMAIL", "admin@ajkeralokitosokal.com"),
		AdminPassword:    get("ADMIN_PASSWORD", "ChangeMe!2026"),
	}
}

func get(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func getBool(k string, def bool) bool {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
