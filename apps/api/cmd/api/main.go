package main

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/sabbir073/notun-chitro/apps/api/internal/ai"
	"github.com/sabbir073/notun-chitro/apps/api/internal/api"
	"github.com/sabbir073/notun-chitro/apps/api/internal/auth"
	"github.com/sabbir073/notun-chitro/apps/api/internal/cache"
	"github.com/sabbir073/notun-chitro/apps/api/internal/config"
	"github.com/sabbir073/notun-chitro/apps/api/internal/db"
	"github.com/sabbir073/notun-chitro/apps/api/internal/media"
	"github.com/sabbir073/notun-chitro/apps/api/internal/secure"
	"github.com/sabbir073/notun-chitro/apps/api/internal/settings"
	"github.com/sabbir073/notun-chitro/apps/api/internal/wpimport"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	cfg := config.Load()
	ctx := context.Background()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	must(err)
	must(db.Migrate(ctx, pool))
	must(db.SeedEssentials(ctx, pool, cfg.AdminEmail, cfg.AdminPassword))

	ropt, err := redis.ParseURL(cfg.RedisURL)
	must(err)
	rdb := redis.NewClient(ropt)

	box, err := secure.New(cfg.MasterKey)
	must(err)
	store, err := media.NewStore(cfg.MinioEndpoint, cfg.MinioAccessKey, cfg.MinioSecretKey, cfg.MinioBucket, cfg.MinioUseSSL)
	must(err)

	if cfg.SeedDemo {
		up := func(ctx context.Context, data []byte, filename string) (string, error) {
			info, err := store.Put(ctx, bytes.NewReader(data), 10<<20, filename)
			if err != nil {
				return "", err
			}
			return info.Key, nil
		}
		if err := db.SeedDemo(ctx, pool, up); err != nil {
			slog.Error("demo seed failed", "err", err)
		}
		if err := db.SeedDemoExtras(ctx, pool, up); err != nil {
			slog.Error("demo extras failed", "err", err)
		}
	}
	st := settings.New(pool, rdb, box)
	srv := &api.Server{
		Cfg: cfg, DB: pool, Cache: cache.New(rdb), Settings: st, AI: ai.New(pool, st),
		Auth:  &auth.Service{DB: pool, CookieSecure: cfg.CookieSecure, CookieDomain: cfg.CookieDomain},
		Media: store, WPImport: wpimport.Routes(pool, store),
	}
	httpSrv := &http.Server{Addr: cfg.HTTPAddr, Handler: srv.Router(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		slog.Info("api listening", "addr", cfg.HTTPAddr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http", "err", err)
			os.Exit(1)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	sctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	httpSrv.Shutdown(sctx)
}

func must(err error) {
	if err != nil {
		slog.Error("startup failed", "err", err)
		os.Exit(1)
	}
}
