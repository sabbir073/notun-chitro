// Package worker runs background jobs: outbox relay, cache purge on publish,
// scheduled publishing, view counter flush and widget data refresh.
package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/redis/go-redis/v9"

	"github.com/sabbir073/notun-chitro/apps/api/internal/api"
	"github.com/sabbir073/notun-chitro/apps/api/internal/cache"
	"github.com/sabbir073/notun-chitro/apps/api/internal/config"
	"github.com/sabbir073/notun-chitro/apps/api/internal/events"
	"github.com/sabbir073/notun-chitro/apps/api/internal/push"
	"github.com/sabbir073/notun-chitro/apps/api/internal/settings"
)

type Worker struct {
	Cfg      config.Config
	DB       *pgxpool.Pool
	RDB      *redis.Client
	Cache    *cache.Cache
	Settings *settings.Service
	JS       nats.JetStreamContext
	HTTP     *http.Client
}

func (w *Worker) Run(ctx context.Context) error {
	go events.Relay(ctx, w.DB, w.JS)
	go w.every(ctx, 15*time.Second, "scheduler", w.publishScheduled)
	go w.every(ctx, 30*time.Second, "views", w.flushViews)
	go w.every(ctx, 30*time.Minute, "weather", w.refreshWeather)
	go w.every(ctx, time.Hour, "prayer", w.refreshPrayer)
	go w.every(ctx, 3*time.Hour, "currency", w.refreshCurrency)
	go w.every(ctx, time.Hour, "cleanup", w.cleanup)
	go w.every(ctx, 10*time.Second, "events", w.flushEvents)

	sub, err := w.JS.PullSubscribe("content.>", "cache-purger", nats.BindStream(events.Stream), nats.AckWait(60*time.Second), nats.MaxDeliver(8))
	if err != nil {
		return err
	}
	for ctx.Err() == nil {
		msgs, err := sub.Fetch(20, nats.MaxWait(5*time.Second))
		if err != nil && err != nats.ErrTimeout {
			if ctx.Err() == nil {
				slog.Warn("fetch", "err", err)
				time.Sleep(time.Second)
			}
			continue
		}
		for _, m := range msgs {
			var ev events.Event
			if json.Unmarshal(m.Data, &ev) != nil {
				m.Term()
				continue
			}
			if err := w.handle(ctx, ev); err != nil {
				slog.Warn("event failed, will retry", "type", ev.Type, "err", err)
				m.NakWithDelay(5 * time.Second)
				continue
			}
			m.Ack()
		}
	}
	return nil
}

func (w *Worker) every(ctx context.Context, d time.Duration, name string, fn func(context.Context) error) {
	run := func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("job panic", "job", name, "panic", r)
			}
		}()
		if err := fn(ctx); err != nil {
			slog.Warn("job failed", "job", name, "err", err)
		}
	}
	run()
	t := time.NewTicker(d)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			run()
		}
	}
}

// handle clears every cache layer that may hold content touched by ev.
func (w *Worker) handle(ctx context.Context, ev events.Event) error {
	if ev.Type == "push.send" {
		w.Settings.Refresh()
		w.sendPush(ctx, ev, "")
		return nil
	}
	// Layer 3: Redis versioned keys.
	w.Cache.Bump(ctx)

	tags := append([]string{"content"}, ev.Tags...)
	paths := append([]string{}, ev.Paths...)
	articlePath := ""
	if ev.ArticleID > 0 {
		tags = append(tags, "article:"+strconv.FormatInt(ev.ArticleID, 10))
		var sec, slug string
		if w.DB.QueryRow(ctx, `SELECT coalesce(s.slug,''), a.slug FROM articles a LEFT JOIN sections s ON s.id=a.primary_section_id WHERE a.id=$1`, ev.ArticleID).Scan(&sec, &slug) == nil {
			articlePath = fmt.Sprintf("/%s/%d/%s", sec, ev.ArticleID, slug)
			paths = append(paths, articlePath, "/"+sec, "/", "/latest")
		}
	}
	// Layer 2: Next.js data cache.
	body, _ := json.Marshal(map[string]any{"tags": tags, "paths": paths})
	req, _ := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(w.Cfg.WebInternalURL, "/")+"/api/revalidate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Revalidate-Secret", w.Cfg.RevalidateSecret)
	resp, err := w.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("revalidate web: %w", err)
	}
	resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("revalidate web: HTTP %d", resp.StatusCode)
	}
	// Layer 1: Cloudflare edge, purge exact URLs.
	if w.Settings.Bool(ctx, "cf_enabled") {
		if err := w.purgeCloudflare(ctx, paths); err != nil {
			slog.Warn("cloudflare purge failed", "err", err)
		}
	}
	w.sendPush(ctx, ev, articlePath)
	slog.Info("caches cleared", "type", ev.Type, "article", ev.ArticleID, "paths", len(paths))
	return nil
}

func (w *Worker) purgeCloudflare(ctx context.Context, paths []string) error {
	zone, token := w.Settings.String(ctx, "cf_zone_id"), w.Settings.String(ctx, "cf_api_token")
	site := strings.TrimRight(w.Settings.String(ctx, "site_url"), "/")
	if zone == "" || token == "" || site == "" || len(paths) == 0 {
		return nil
	}
	files := []string{}
	for _, p := range paths {
		files = append(files, site+p)
	}
	for len(files) > 0 {
		n := min(30, len(files))
		body, _ := json.Marshal(map[string]any{"files": files[:n]})
		files = files[n:]
		req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.cloudflare.com/client/v4/zones/"+zone+"/purge_cache", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		resp, err := w.HTTP.Do(req)
		if err != nil {
			return err
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			return fmt.Errorf("HTTP %d %s", resp.StatusCode, b)
		}
	}
	return nil
}

func (w *Worker) publishScheduled(ctx context.Context) error {
	rows, err := w.DB.Query(ctx, `SELECT id FROM articles WHERE status='scheduled' AND scheduled_at <= now() LIMIT 50`)
	if err != nil {
		return err
	}
	ids := []int64{}
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		ids = append(ids, id)
	}
	rows.Close()
	for _, id := range ids {
		if err := api.PublishNow(ctx, w.DB, id); err != nil {
			slog.Warn("scheduled publish failed", "id", id, "err", err)
			continue
		}
		w.DB.Exec(ctx, `INSERT INTO audit_logs(action,entity,entity_id) VALUES('article.publish_scheduled','article',$1)`, strconv.FormatInt(id, 10))
		slog.Info("scheduled article published", "id", id)
	}
	return nil
}

func (w *Worker) flushViews(ctx context.Context) error {
	// Atomically take the pending counters.
	tmp := fmt.Sprintf("views:flush:%d", time.Now().UnixNano())
	if err := w.RDB.Rename(ctx, "views:pending", tmp).Err(); err != nil {
		return nil // nothing pending
	}
	vals, err := w.RDB.HGetAll(ctx, tmp).Result()
	if err != nil {
		return err
	}
	for k, v := range vals {
		id, _ := strconv.ParseInt(k, 10, 64)
		n, _ := strconv.ParseInt(v, 10, 64)
		w.DB.Exec(ctx, `UPDATE articles SET view_count=view_count+$2 WHERE id=$1`, id, n)
		w.DB.Exec(ctx, `INSERT INTO article_stats_daily(article_id, day, views) VALUES($1,(now() AT TIME ZONE 'Asia/Dhaka')::date,$2)
			ON CONFLICT (article_id, day) DO UPDATE SET views=article_stats_daily.views+EXCLUDED.views`, id, n)
	}
	w.RDB.Del(ctx, tmp)
	return nil
}

func (w *Worker) cleanup(ctx context.Context) error {
	w.DB.Exec(ctx, `DELETE FROM staff_sessions WHERE expires_at < now()`)
	w.DB.Exec(ctx, `DELETE FROM reader_sessions WHERE expires_at < now()`)
	w.DB.Exec(ctx, `DELETE FROM page_events WHERE at < now() - interval '90 days'`)
	w.DB.Exec(ctx, `DELETE FROM reader_history WHERE read_at < now() - interval '90 days'`)
	w.DB.Exec(ctx, `DELETE FROM outbox_events WHERE sent_at < now() - interval '7 days'`)
	w.DB.Exec(ctx, `UPDATE breaking_news SET is_active=false WHERE is_active AND expires_at < now()`)
	w.DB.Exec(ctx, `UPDATE articles SET locked_by=NULL, locked_at=NULL WHERE locked_at < now() - interval '2 hours'`)
	return nil
}

func (w *Worker) getJSON(ctx context.Context, url string, out any) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("User-Agent", "alokitosokal-widgets/1.0")
	resp, err := w.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (w *Worker) saveWidget(ctx context.Context, key, source string, data any) {
	b, _ := json.Marshal(data)
	// Never overwrite values an editor entered by hand within the last 6 hours.
	w.DB.Exec(ctx, `INSERT INTO widget_data(key,data,source,fetched_at) VALUES($1,$2,$3,now())
		ON CONFLICT (key) DO UPDATE SET data=EXCLUDED.data, source=EXCLUDED.source, fetched_at=now()
		WHERE widget_data.source <> 'manual' OR widget_data.fetched_at < now() - interval '6 hours'`, key, b, source)
	w.Cache.Bump(ctx)
}

// sendPush delivers the notification attached to an event, after caches are clear.
func (w *Worker) sendPush(ctx context.Context, ev events.Event, articlePath string) {
	if ev.Push == nil {
		return
	}
	msg := push.Message{Title: ev.Push.Title, Body: ev.Push.Body, URL: ev.Push.URL, By: ev.Push.By, Tag: ev.Type}
	if msg.URL == "" {
		msg.URL = articlePath
	}
	if msg.URL == "" {
		msg.URL = "/"
	}
	if _, _, err := push.Send(ctx, w.DB, w.Settings, msg); err != nil {
		slog.Info("web push skipped", "reason", err.Error())
	}
}

// flushEvents moves first-party analytics events from Redis into Postgres in batches.
func (w *Worker) flushEvents(ctx context.Context) error {
	for round := 0; round < 20; round++ {
		vals, err := w.RDB.LPopCount(ctx, "events:q", 500).Result()
		if err != nil || len(vals) == 0 {
			return nil
		}
		rows := [][]any{}
		for _, v := range vals {
			var e struct {
				T, P, S, D, H, O string
				A, At            int64
			}
			if json.Unmarshal([]byte(v), &e) != nil {
				continue
			}
			var aid *int64
			if e.A > 0 {
				aid = &e.A
			}
			rows = append(rows, []any{time.Unix(e.At, 0), e.T, aid, e.P, e.H, e.O, e.D, e.S})
		}
		if _, err := w.DB.CopyFrom(ctx, pgx.Identifier{"page_events"}, []string{"at", "type", "article_id", "path", "referrer", "source", "device", "session"}, pgx.CopyFromRows(rows)); err != nil {
			return err
		}
	}
	return nil
}
