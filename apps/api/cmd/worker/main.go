package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/sabbir073/notun-chitro/apps/api/internal/cache"
	"github.com/sabbir073/notun-chitro/apps/api/internal/config"
	"github.com/sabbir073/notun-chitro/apps/api/internal/db"
	"github.com/sabbir073/notun-chitro/apps/api/internal/events"
	"github.com/sabbir073/notun-chitro/apps/api/internal/secure"
	"github.com/sabbir073/notun-chitro/apps/api/internal/settings"
	"github.com/sabbir073/notun-chitro/apps/api/internal/worker"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	cfg := config.Load()
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	must(err)
	must(db.Migrate(ctx, pool))
	ropt, err := redis.ParseURL(cfg.RedisURL)
	must(err)
	rdb := redis.NewClient(ropt)
	box, err := secure.New(cfg.MasterKey)
	must(err)
	nc, js, err := events.Connect(cfg.NatsURL)
	must(err)
	defer nc.Drain()

	w := &worker.Worker{Cfg: cfg, DB: pool, RDB: rdb, Cache: cache.New(rdb), Settings: settings.New(pool, rdb, box), JS: js,
		HTTP: &http.Client{Timeout: 20 * time.Second}}
	slog.Info("worker started")
	if err := w.Run(ctx); err != nil {
		slog.Error("worker", "err", err)
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		slog.Error("startup failed", "err", err)
		os.Exit(1)
	}
}
