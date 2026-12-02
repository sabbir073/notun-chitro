package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/sabbir073/notun-chitro/apps/api/internal/auth"
	"github.com/sabbir073/notun-chitro/apps/api/internal/events"
	"github.com/sabbir073/notun-chitro/apps/api/internal/httpx"
	"github.com/sabbir073/notun-chitro/apps/api/internal/push"
)

// ───────── Web push ─────────

func (s *Server) pubPushSubscribe(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if !s.Settings.Bool(ctx, "push_enabled") {
		return httpx.Err(403, "ওয়েব পুশ চালু নেই")
	}
	var in struct {
		Endpoint string `json:"endpoint"`
		Keys     struct {
			P256dh string `json:"p256dh"`
			Auth   string `json:"auth"`
		} `json:"keys"`
		DistrictID int `json:"district_id"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	u, err := url.Parse(in.Endpoint)
	if err != nil || u.Scheme != "https" || !pushHost(u.Hostname()) || in.Keys.P256dh == "" || in.Keys.Auth == "" || len(in.Endpoint) > 1000 {
		return httpx.Err(400, "অবৈধ সাবস্ক্রিপশন")
	}
	if err := s.rateLimit(ctx, "push:"+auth.ClientIP(r), 20, time.Hour); err != nil {
		return err
	}
	var rid *int64
	if rd := s.reader(r); rd != nil {
		rid = &rd.ID
	}
	_, err = s.DB.Exec(ctx, `INSERT INTO push_subscriptions(endpoint,p256dh,auth,reader_id,district_id) VALUES($1,$2,$3,$4,nullif($5,0))
		ON CONFLICT (endpoint) DO UPDATE SET p256dh=EXCLUDED.p256dh, auth=EXCLUDED.auth, reader_id=coalesce(EXCLUDED.reader_id, push_subscriptions.reader_id)`,
		in.Endpoint, in.Keys.P256dh, in.Keys.Auth, rid, in.DistrictID)
	if err != nil {
		return err
	}
	httpx.OK(w, map[string]any{"ok": true})
	return nil
}

func (s *Server) pubPushUnsubscribe(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Endpoint string `json:"endpoint"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	s.DB.Exec(r.Context(), `DELETE FROM push_subscriptions WHERE endpoint=$1`, in.Endpoint)
	httpx.OK(w, map[string]any{"ok": true})
	return nil
}

func (s *Server) adminPush(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var subs int
	s.DB.QueryRow(ctx, `SELECT count(*) FROM push_subscriptions`).Scan(&subs)
	log := []map[string]any{}
	rows, _ := s.DB.Query(ctx, `SELECT l.id, l.title, l.url, l.sent, l.failed, coalesce(u.name,'স্বয়ংক্রিয়'), l.created_at FROM push_log l LEFT JOIN staff_users u ON u.id=l.created_by ORDER BY l.id DESC LIMIT 50`)
	for rows.Next() {
		var id int64
		var title, u, by string
		var sent, failed int
		var at time.Time
		rows.Scan(&id, &title, &u, &sent, &failed, &by, &at)
		log = append(log, map[string]any{"id": id, "title": title, "url": u, "sent": sent, "failed": failed, "by": by, "created_at": at})
	}
	rows.Close()
	httpx.OK(w, map[string]any{"subscribers": subs, "log": log, "enabled": s.Settings.Bool(ctx, "push_enabled"),
		"has_keys": s.Settings.String(ctx, "vapid_public_key") != "" && s.Settings.String(ctx, "vapid_private_key") != ""})
	return nil
}

func (s *Server) adminPushKeys(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	priv, pub, err := push.GenerateKeys()
	if err != nil {
		return err
	}
	if _, err := s.Settings.Update(ctx, map[string]any{"vapid_public_key": pub, "vapid_private_key": priv}, auth.FromCtx(ctx).ID); err != nil {
		return err
	}
	s.audit(ctx, r, "push.keys", "settings", "vapid", nil)
	s.structureChanged(ctx, "settings.changed")
	httpx.OK(w, map[string]any{"ok": true, "public_key": pub})
	return nil
}

func (s *Server) adminPushSend(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var in struct{ Title, Body, URL string }
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return httpx.Err(400, "নোটিফিকেশনের শিরোনাম দিন")
	}
	if !s.Settings.Bool(ctx, "push_enabled") || s.Settings.String(ctx, "vapid_private_key") == "" {
		return httpx.Err(400, push.ErrDisabled.Error())
	}
	u := auth.FromCtx(ctx)
	if err := events.EmitPool(ctx, s.DB, events.Event{Type: "push.send", Push: &events.PushMsg{Title: in.Title, Body: in.Body, URL: trimOr(in.URL, "/"), By: u.ID}}); err != nil {
		return err
	}
	s.audit(ctx, r, "push.send", "push", "", in)
	httpx.OK(w, map[string]any{"ok": true})
	return nil
}

// ───────── First-party events ─────────

type rawEvent struct {
	T string `json:"t"`           // type
	A int64  `json:"a,omitempty"` // article id
	P string `json:"p,omitempty"` // path (or search term)
	R string `json:"r,omitempty"` // referrer URL
	S string `json:"s,omitempty"` // anonymous session id
	D string `json:"d,omitempty"` // device, set by the server
	H string `json:"h,omitempty"` // referrer host, set by the server
	O string `json:"o,omitempty"` // source, set by the server
	At int64 `json:"at,omitempty"`
}

var eventTypes = map[string]bool{"view": true, "read": true, "share": true, "search": true, "push_click": true, "save": true}

func deviceOf(ua string) string {
	l := strings.ToLower(ua)
	switch {
	case strings.Contains(l, "ipad") || strings.Contains(l, "tablet"):
		return "tablet"
	case strings.Contains(l, "mobi") || strings.Contains(l, "android") || strings.Contains(l, "iphone"):
		return "mobile"
	}
	return "desktop"
}

func isBot(ua string) bool {
	l := strings.ToLower(ua)
	return l == "" || strings.Contains(l, "bot") || strings.Contains(l, "spider") || strings.Contains(l, "crawl") || strings.Contains(l, "headless") && strings.Contains(l, "lighthouse")
}

func (s *Server) sourceOf(ctx context.Context, ref string) (host, source string) {
	if ref == "" {
		return "", "direct"
	}
	u, err := url.Parse(ref)
	if err != nil || u.Host == "" {
		return "", "direct"
	}
	host = strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	site, _ := url.Parse(s.Settings.String(ctx, "site_url"))
	if site != nil && strings.TrimPrefix(site.Hostname(), "www.") == host || host == "localhost" {
		return host, "internal"
	}
	for _, k := range []string{"google.", "bing.", "duckduckgo.", "yahoo.", "yandex."} {
		if strings.Contains(host, k) {
			return host, "search"
		}
	}
	for _, k := range []string{"facebook.", "fb.", "t.co", "twitter.", "x.com", "instagram.", "youtube.", "whatsapp.", "t.me", "telegram.", "linkedin.", "tiktok.", "messenger."} {
		if strings.Contains(host, k) {
			return host, "social"
		}
	}
	return host, "other"
}

func (s *Server) enqueueEvents(r *http.Request, evs []rawEvent) {
	ctx := r.Context()
	if !s.Settings.Bool(ctx, "first_party_stats") || isBot(r.UserAgent()) {
		return
	}
	dev := deviceOf(r.UserAgent())
	pipe := s.Cache.Redis().Pipeline()
	n := 0
	for _, e := range evs {
		if !eventTypes[e.T] || len(e.P) > 300 || len(e.S) > 40 {
			continue
		}
		e.H, e.O = s.sourceOf(ctx, e.R)
		e.R, e.D, e.At = "", dev, time.Now().Unix()
		b, _ := json.Marshal(e)
		pipe.RPush(ctx, "events:q", b)
		if e.T == "view" && e.S != "" {
			// Real-time: one HyperLogLog of sessions per minute.
			mk := fmt.Sprintf("live:min:%d", time.Now().Unix()/60)
			pipe.PFAdd(ctx, mk, e.S)
			pipe.Expire(ctx, mk, 20*time.Minute)
		}
		n++
		if n >= 20 {
			break
		}
	}
	if n > 0 {
		pipe.Exec(ctx)
	}
}

func (s *Server) pubEvents(w http.ResponseWriter, r *http.Request) error {
	body, _ := io.ReadAll(io.LimitReader(r.Body, 16<<10))
	var in struct {
		Events []rawEvent `json:"events"`
	}
	if json.Unmarshal(body, &in) == nil {
		s.enqueueEvents(r, in.Events)
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(204)
	return nil
}

// ───────── Analytics for the CMS ─────────

func (s *Server) adminAnalytics(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	days := min(httpx.QueryInt(r, "days", 7), 90)
	since := fmt.Sprintf("(now() AT TIME ZONE 'Asia/Dhaka')::date - %d", days-1)
	group := func(q string, args ...any) []map[string]any {
		out := []map[string]any{}
		rows, err := s.DB.Query(ctx, q, args...)
		if err != nil {
			return out
		}
		defer rows.Close()
		for rows.Next() {
			vals, _ := rows.Values()
			m := map[string]any{}
			for i, f := range rows.FieldDescriptions() {
				m[f.Name] = vals[i]
			}
			out = append(out, m)
		}
		return out
	}
	rdb := s.Cache.Redis()
	now := time.Now().Unix() / 60
	keys := []string{}
	for i := int64(0); i < 5; i++ {
		keys = append(keys, fmt.Sprintf("live:min:%d", now-i))
	}
	live, _ := rdb.PFCount(ctx, keys...).Result()
	out := map[string]any{
		"days":         days,
		"live_readers": live,
		"daily": group(`SELECT to_char(d.day,'YYYY-MM-DD') AS day, coalesce(v.views,0)::bigint AS views, coalesce(e.sessions,0)::bigint AS sessions
			FROM generate_series(`+since+`, (now() AT TIME ZONE 'Asia/Dhaka')::date, interval '1 day') AS d(day)
			LEFT JOIN (SELECT day, sum(views) views FROM article_stats_daily GROUP BY day) v ON v.day=d.day::date
			LEFT JOIN (SELECT (at AT TIME ZONE 'Asia/Dhaka')::date AS day, count(DISTINCT session) sessions FROM page_events WHERE type='view' GROUP BY 1) e ON e.day=d.day::date
			ORDER BY d.day`),
		"sources": group(`SELECT source AS name, count(*)::bigint AS n FROM page_events WHERE type='view' AND source<>'internal' AND (at AT TIME ZONE 'Asia/Dhaka')::date >= ` + since + ` GROUP BY 1 ORDER BY 2 DESC`),
		"devices": group(`SELECT device AS name, count(*)::bigint AS n FROM page_events WHERE type='view' AND (at AT TIME ZONE 'Asia/Dhaka')::date >= ` + since + ` GROUP BY 1 ORDER BY 2 DESC`),
		"referrers": group(`SELECT referrer AS name, count(*)::bigint AS n FROM page_events WHERE type='view' AND source NOT IN ('internal','direct') AND referrer<>'' AND (at AT TIME ZONE 'Asia/Dhaka')::date >= ` + since + ` GROUP BY 1 ORDER BY 2 DESC LIMIT 10`),
		"searches": group(`SELECT path AS name, count(*)::bigint AS n FROM page_events WHERE type='search' AND path<>'' AND (at AT TIME ZONE 'Asia/Dhaka')::date >= ` + since + ` GROUP BY 1 ORDER BY 2 DESC LIMIT 10`),
		"shares": group(`SELECT path AS name, count(*)::bigint AS n FROM page_events WHERE type='share' AND (at AT TIME ZONE 'Asia/Dhaka')::date >= ` + since + ` GROUP BY 1 ORDER BY 2 DESC LIMIT 10`),
		"top_articles": group(`SELECT a.id, a.headline, coalesce(u.name, a.byline) AS author, sum(d.views)::bigint AS views,
			(SELECT count(*) FROM page_events e WHERE e.article_id=a.id AND e.type='read' AND (e.at AT TIME ZONE 'Asia/Dhaka')::date >= ` + since + `)::bigint AS reads
			FROM article_stats_daily d JOIN articles a ON a.id=d.article_id LEFT JOIN staff_users u ON u.id=a.author_id
			WHERE d.day >= ` + since + ` GROUP BY a.id, u.name ORDER BY views DESC LIMIT 20`),
		"sections": group(`SELECT s.name, sum(d.views)::bigint AS n FROM article_stats_daily d JOIN articles a ON a.id=d.article_id JOIN sections s ON s.id=a.primary_section_id
			WHERE d.day >= ` + since + ` GROUP BY s.name ORDER BY n DESC LIMIT 12`),
		"reporters": group(`SELECT u.id, u.name, coalesce(ro.name,'') AS role,
			(SELECT count(*) FROM articles a WHERE a.author_id=u.id AND a.status='published' AND (a.published_at AT TIME ZONE 'Asia/Dhaka')::date >= ` + since + `)::bigint AS published,
			(SELECT count(*) FROM articles a WHERE a.author_id=u.id AND a.status IN ('draft','review'))::bigint AS in_progress,
			coalesce((SELECT sum(d.views) FROM article_stats_daily d JOIN articles a ON a.id=d.article_id WHERE a.author_id=u.id AND d.day >= ` + since + `),0)::bigint AS views
			FROM staff_users u LEFT JOIN roles ro ON ro.id=u.role_id WHERE u.is_active ORDER BY views DESC, published DESC LIMIT 100`),
	}
	var readers, subs, comments int
	s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM readers), (SELECT count(*) FROM push_subscriptions), (SELECT count(*) FROM comments WHERE (created_at AT TIME ZONE 'Asia/Dhaka')::date >= `+since+`)`).Scan(&readers, &subs, &comments)
	out["readers"], out["push_subscribers"], out["comments"] = readers, subs, comments
	httpx.OK(w, out)
	return nil
}

func (s *Server) adminReaders(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	page := httpx.QueryInt(r, "page", 1)
	q := "%" + strings.TrimSpace(r.URL.Query().Get("q")) + "%"
	rows, err := s.DB.Query(ctx, `SELECT r.id, r.name, r.email, r.is_active, r.google_sub IS NOT NULL, coalesce(d.name_bn,''), r.created_at, r.last_login_at,
		(SELECT count(*) FROM comments c WHERE c.reader_id=r.id), (SELECT count(*) FROM reader_saved x WHERE x.reader_id=r.id)
		FROM readers r LEFT JOIN districts d ON d.id=r.district_id WHERE r.name ILIKE $1 OR r.email ILIKE $1 ORDER BY r.id DESC LIMIT 50 OFFSET $2`, q, (page-1)*50)
	if err != nil {
		return err
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id int64
		var name, email, dist string
		var active, google bool
		var created time.Time
		var last *time.Time
		var comments, saved int
		rows.Scan(&id, &name, &email, &active, &google, &dist, &created, &last, &comments, &saved)
		items = append(items, map[string]any{"id": id, "name": name, "email": email, "is_active": active, "google": google, "district": dist,
			"created_at": created, "last_login_at": last, "comments": comments, "saved": saved})
	}
	var total int
	s.DB.QueryRow(ctx, `SELECT count(*) FROM readers`).Scan(&total)
	httpx.OK(w, map[string]any{"items": items, "total": total, "page": page, "has_more": len(items) == 50})
	return nil
}

func (s *Server) adminReaderSet(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	id := httpx.ParamInt(r, "id")
	var in struct {
		IsActive bool `json:"is_active"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	s.DB.Exec(ctx, `UPDATE readers SET is_active=$2 WHERE id=$1`, id, in.IsActive)
	if !in.IsActive {
		s.DB.Exec(ctx, `DELETE FROM reader_sessions WHERE reader_id=$1`, id)
	}
	s.audit(ctx, r, "reader.set", "reader", strconv.FormatInt(id, 10), in)
	httpx.OK(w, map[string]any{"ok": true})
	return nil
}

// pushHost reports whether host belongs to a browser push service. Anything else is refused,
// so nobody can make the worker send requests to an address of their choosing.
func pushHost(host string) bool {
	host = strings.ToLower(host)
	for _, ok := range []string{"fcm.googleapis.com", "android.googleapis.com", "push.services.mozilla.com", "notify.windows.com", "push.apple.com"} {
		if host == ok || strings.HasSuffix(host, "."+ok) {
			return true
		}
	}
	return false
}
