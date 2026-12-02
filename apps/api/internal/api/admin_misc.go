package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/sabbir073/notun-chitro/apps/api/internal/auth"
	"github.com/sabbir073/notun-chitro/apps/api/internal/events"
	"github.com/sabbir073/notun-chitro/apps/api/internal/httpx"
	mailer "github.com/sabbir073/notun-chitro/apps/api/internal/mail"
	"github.com/sabbir073/notun-chitro/apps/api/internal/settings"
)

// ───────── Comments ─────────

func (s *Server) listComments(w http.ResponseWriter, r *http.Request) error {
	status := trimOr(r.URL.Query().Get("status"), "pending")
	page := httpx.QueryInt(r, "page", 1)
	rows, err := s.DB.Query(r.Context(), `SELECT c.id, c.article_id, a.headline, c.name, c.body, c.status, c.risk_score, c.created_at, count(*) OVER()
		FROM comments c JOIN articles a ON a.id=c.article_id WHERE c.status=$1 ORDER BY c.risk_score DESC, c.created_at DESC LIMIT 50 OFFSET $2`, status, (page-1)*50)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []map[string]any{}
	total := 0
	for rows.Next() {
		var id, aid int64
		var head, name, body, st string
		var risk float32
		var at time.Time
		rows.Scan(&id, &aid, &head, &name, &body, &st, &risk, &at, &total)
		out = append(out, map[string]any{"id": id, "article_id": aid, "headline": head, "name": name, "body": body, "status": st, "risk_score": risk, "created_at": at})
	}
	counts := map[string]int{}
	cr, _ := s.DB.Query(r.Context(), `SELECT status, count(*) FROM comments GROUP BY status`)
	for cr.Next() {
		var st string
		var n int
		cr.Scan(&st, &n)
		counts[st] = n
	}
	cr.Close()
	httpx.OK(w, map[string]any{"items": out, "total": total, "counts": counts})
	return nil
}

func (s *Server) moderateComments(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		IDs    []int64 `json:"ids"`
		Status string  `json:"status"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.Status != "approved" && in.Status != "rejected" && in.Status != "spam" && in.Status != "pending" {
		return httpx.Err(400, "অবৈধ অবস্থা")
	}
	u := auth.FromCtx(r.Context())
	s.DB.Exec(r.Context(), `UPDATE comments SET status=$2, moderated_by=$3, moderated_at=now() WHERE id = ANY($1)`, in.IDs, in.Status, u.ID)
	s.Cache.Bump(r.Context())
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

// ───────── Polls ─────────

type PollOption struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
	Votes int64  `json:"votes"`
}

type Poll struct {
	ID         int64        `json:"id"`
	Question   string       `json:"question"`
	IsActive   bool         `json:"is_active"`
	ShowOnHome bool         `json:"show_on_home"`
	EndsAt     *time.Time   `json:"ends_at"`
	CreatedAt  time.Time    `json:"created_at"`
	Options    []PollOption `json:"options"`
	Total      int64        `json:"total"`
}

func (s *Server) loadPoll(ctx context.Context, id int64) (*Poll, error) {
	p := &Poll{}
	q := `SELECT id, question, is_active, show_on_home, ends_at, created_at FROM polls WHERE `
	var err error
	if id > 0 {
		err = s.DB.QueryRow(ctx, q+`id=$1`, id).Scan(&p.ID, &p.Question, &p.IsActive, &p.ShowOnHome, &p.EndsAt, &p.CreatedAt)
	} else {
		err = s.DB.QueryRow(ctx, q+`is_active AND show_on_home ORDER BY id DESC LIMIT 1`).Scan(&p.ID, &p.Question, &p.IsActive, &p.ShowOnHome, &p.EndsAt, &p.CreatedAt)
	}
	if err != nil {
		return nil, err
	}
	rows, _ := s.DB.Query(ctx, `SELECT id, label, votes FROM poll_options WHERE poll_id=$1 ORDER BY sort, id`, p.ID)
	p.Options = []PollOption{}
	for rows.Next() {
		var o PollOption
		rows.Scan(&o.ID, &o.Label, &o.Votes)
		p.Total += o.Votes
		p.Options = append(p.Options, o)
	}
	rows.Close()
	return p, nil
}

func (s *Server) listPolls(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.DB.Query(r.Context(), `SELECT id FROM polls ORDER BY id DESC LIMIT 100`)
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
	out := []*Poll{}
	for _, id := range ids {
		if p, err := s.loadPoll(r.Context(), id); err == nil {
			out = append(out, p)
		}
	}
	httpx.OK(w, out)
	return nil
}

func (s *Server) savePoll(w http.ResponseWriter, r *http.Request) error {
	var in Poll
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if strings.TrimSpace(in.Question) == "" || len(in.Options) < 2 {
		return httpx.Err(400, "প্রশ্ন ও কমপক্ষে দুটি উত্তর দিন")
	}
	ctx := r.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	id := httpx.ParamInt(r, "id")
	if id == 0 {
		tx.QueryRow(ctx, `INSERT INTO polls(question,is_active,show_on_home,ends_at) VALUES($1,$2,$3,$4) RETURNING id`, in.Question, in.IsActive, in.ShowOnHome, in.EndsAt).Scan(&id)
	} else {
		tx.Exec(ctx, `UPDATE polls SET question=$2, is_active=$3, show_on_home=$4, ends_at=$5 WHERE id=$1`, id, in.Question, in.IsActive, in.ShowOnHome, in.EndsAt)
	}
	keep := []int64{}
	for i, o := range in.Options {
		if strings.TrimSpace(o.Label) == "" {
			continue
		}
		if o.ID > 0 {
			tx.Exec(ctx, `UPDATE poll_options SET label=$3, sort=$4 WHERE id=$1 AND poll_id=$2`, o.ID, id, o.Label, i)
			keep = append(keep, o.ID)
		} else {
			var oid int64
			tx.QueryRow(ctx, `INSERT INTO poll_options(poll_id,label,sort) VALUES($1,$2,$3) RETURNING id`, id, o.Label, i).Scan(&oid)
			keep = append(keep, oid)
		}
	}
	tx.Exec(ctx, `DELETE FROM poll_options WHERE poll_id=$1 AND NOT (id = ANY($2))`, id, keep)
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.homeChanged(ctx)
	p, _ := s.loadPoll(ctx, id)
	httpx.OK(w, p)
	return nil
}

func (s *Server) deletePoll(w http.ResponseWriter, r *http.Request) error {
	s.DB.Exec(r.Context(), `DELETE FROM polls WHERE id=$1`, httpx.ParamInt(r, "id"))
	s.homeChanged(r.Context())
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

// ───────── Ads ─────────

var AdSlots = []map[string]string{
	{"key": "header_leaderboard", "label": "হেডার লিডারবোর্ড", "size": "970×90 / 320×100"},
	{"key": "home_leaderboard", "label": "প্রথম পাতা — লিডের নিচে", "size": "970×90"},
	{"key": "home_between", "label": "প্রথম পাতা — বিভাগের মাঝে", "size": "970×250"},
	{"key": "sidebar_top", "label": "সাইডবার উপরে", "size": "300×250"},
	{"key": "sidebar_sticky", "label": "সাইডবার স্টিকি", "size": "300×600"},
	{"key": "article_inline_1", "label": "খবরের ভেতরে ১", "size": "300×250 / 728×90"},
	{"key": "article_inline_2", "label": "খবরের ভেতরে ২", "size": "300×250 / 728×90"},
	{"key": "section_top", "label": "বিভাগ পাতা উপরে", "size": "970×90"},
	{"key": "mobile_sticky", "label": "মোবাইল নিচে স্টিকি", "size": "320×50"},
}

type Ad struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Slot        string     `json:"slot"`
	Kind        string     `json:"kind"`
	MediaID     *int64     `json:"media_id"`
	MediaKey    string     `json:"media_key,omitempty"`
	MediaW      int        `json:"media_w,omitempty"`
	MediaH      int        `json:"media_h,omitempty"`
	TargetURL   string     `json:"target_url"`
	HTML        string     `json:"html"`
	Device      string     `json:"device"`
	Priority    int        `json:"priority"`
	IsSponsored bool       `json:"is_sponsored"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	IsActive    bool       `json:"is_active"`
	Impressions int64      `json:"impressions"`
	Clicks      int64      `json:"clicks"`
}

const adSelect = `SELECT a.id, a.name, a.slot, a.kind, a.media_id, coalesce(m.object_key,''), coalesce(m.width,0), coalesce(m.height,0), a.target_url, a.html, a.device, a.priority,
	a.is_sponsored, a.starts_at, a.ends_at, a.is_active, a.impressions, a.clicks FROM ads a LEFT JOIN media m ON m.id=a.media_id`

func (s *Server) ads(ctx context.Context, activeOnly bool) ([]Ad, error) {
	q := adSelect
	if activeOnly {
		q += ` WHERE a.is_active AND (a.starts_at IS NULL OR a.starts_at <= now()) AND (a.ends_at IS NULL OR a.ends_at > now())`
	}
	rows, err := s.DB.Query(ctx, q+` ORDER BY a.slot, a.priority DESC, a.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Ad{}
	for rows.Next() {
		var a Ad
		rows.Scan(&a.ID, &a.Name, &a.Slot, &a.Kind, &a.MediaID, &a.MediaKey, &a.MediaW, &a.MediaH, &a.TargetURL, &a.HTML, &a.Device, &a.Priority,
			&a.IsSponsored, &a.StartsAt, &a.EndsAt, &a.IsActive, &a.Impressions, &a.Clicks)
		out = append(out, a)
	}
	return out, nil
}

func (s *Server) listAds(w http.ResponseWriter, r *http.Request) error {
	l, err := s.ads(r.Context(), false)
	if err != nil {
		return err
	}
	httpx.OK(w, l)
	return nil
}

func (s *Server) adSlots(w http.ResponseWriter, r *http.Request) error {
	httpx.OK(w, AdSlots)
	return nil
}

func (s *Server) saveAd(w http.ResponseWriter, r *http.Request) error {
	var in Ad
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if strings.TrimSpace(in.Name) == "" || in.Slot == "" {
		return httpx.Err(400, "নাম ও স্লট দিন")
	}
	if in.Kind == "" {
		in.Kind = "image"
	}
	if in.Device == "" {
		in.Device = "all"
	}
	id := httpx.ParamInt(r, "id")
	var err error
	if id == 0 {
		err = s.DB.QueryRow(r.Context(), `INSERT INTO ads(name,slot,kind,media_id,target_url,html,device,priority,is_sponsored,starts_at,ends_at,is_active)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id`, in.Name, in.Slot, in.Kind, in.MediaID, in.TargetURL, in.HTML, in.Device, in.Priority, in.IsSponsored, in.StartsAt, in.EndsAt, in.IsActive).Scan(&in.ID)
	} else {
		in.ID = id
		_, err = s.DB.Exec(r.Context(), `UPDATE ads SET name=$2, slot=$3, kind=$4, media_id=$5, target_url=$6, html=$7, device=$8, priority=$9, is_sponsored=$10, starts_at=$11, ends_at=$12, is_active=$13 WHERE id=$1`,
			id, in.Name, in.Slot, in.Kind, in.MediaID, in.TargetURL, in.HTML, in.Device, in.Priority, in.IsSponsored, in.StartsAt, in.EndsAt, in.IsActive)
	}
	if err != nil {
		return err
	}
	s.audit(r.Context(), r, "ads.save", "ad", in.ID, nil)
	s.Cache.Bump(r.Context())
	events.EmitPool(r.Context(), s.DB, events.Event{Type: "ads.changed", Tags: []string{"layout"}})
	httpx.OK(w, in)
	return nil
}

func (s *Server) deleteAd(w http.ResponseWriter, r *http.Request) error {
	s.DB.Exec(r.Context(), `DELETE FROM ads WHERE id=$1`, httpx.ParamInt(r, "id"))
	s.Cache.Bump(r.Context())
	events.EmitPool(r.Context(), s.DB, events.Event{Type: "ads.changed", Tags: []string{"layout"}})
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

// ───────── Widget data ─────────

var WidgetKeys = []map[string]string{
	{"key": "gold", "label": "স্বর্ণের দাম", "hint": `{"unit":"প্রতি ভরি","rows":[{"label":"২২ ক্যারেট","value":"১,৫৮,৮০৫"}]}`},
	{"key": "currency", "label": "মুদ্রা বিনিময় হার (ম্যানুয়াল ওভাররাইড)", "hint": `{"rows":[{"label":"মার্কিন ডলার","value":"১২২.০০"}]}`},
	{"key": "scores", "label": "লাইভ স্কোর", "hint": `{"title":"ক্রিকেট","rows":[{"label":"বাংলাদেশ","value":"২৪৫/৬ (৪৬.২)","live":true}],"note":"লাইভ · তৃতীয় ওয়ানডে, মিরপুর"}`},
	{"key": "dse", "label": "শেয়ারবাজার (DSE)", "hint": `{"rows":[{"label":"ডিএসইএক্স","value":"৫,২১০","change":"+১২"}]}`},
	{"key": "horoscope", "label": "রাশিফল", "hint": `{"rows":[{"label":"মেষ","value":"..."}]}`},
	{"key": "daily_brief", "label": "এআই ডেইলি ব্রিফ (অনুমোদিত)", "hint": `{"title":"৫ মিনিটে আজকের গুরুত্বপূর্ণ সব খবর","edition":"সন্ধ্যা সংস্করণ","items":["..."],"approved":true}`},
	{"key": "prayer", "label": "নামাজের সময় (ওয়ার্কার স্বয়ংক্রিয়ভাবে আনে)", "hint": `{"city":"ঢাকা","rows":[{"label":"ফজর","value":"৫:০৮"}]}`},
	{"key": "weather", "label": "আবহাওয়া (ওয়ার্কার স্বয়ংক্রিয়ভাবে আনে)", "hint": `{"rows":[{"label":"ঢাকা","value":"২১° · কুয়াশা"}]}`},
}

func (s *Server) listWidgetData(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.DB.Query(r.Context(), `SELECT key, data, source, fetched_at FROM widget_data`)
	if err != nil {
		return err
	}
	defer rows.Close()
	vals := map[string]any{}
	for rows.Next() {
		var k, src string
		var data json.RawMessage
		var at time.Time
		rows.Scan(&k, &data, &src, &at)
		vals[k] = map[string]any{"data": data, "source": src, "fetched_at": at}
	}
	httpx.OK(w, map[string]any{"keys": WidgetKeys, "values": vals})
	return nil
}

func (s *Server) saveWidgetData(w http.ResponseWriter, r *http.Request) error {
	key := chi.URLParam(r, "key")
	var in map[string]any
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if _, err := s.DB.Exec(r.Context(), `INSERT INTO widget_data(key,data,source,fetched_at) VALUES($1,$2,'manual',now())
		ON CONFLICT (key) DO UPDATE SET data=EXCLUDED.data, source='manual', fetched_at=now()`, key, jsonb(in)); err != nil {
		return err
	}
	s.audit(r.Context(), r, "widget.save", "widget", key, nil)
	s.Cache.Bump(r.Context())
	events.EmitPool(r.Context(), s.DB, events.Event{Type: "widgets.changed", Tags: []string{"widgets", "home"}})
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

// ───────── Users & roles ─────────

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.DB.Query(r.Context(), `SELECT u.id, u.email, u.name, u.role_id, r.name, r.require_2fa, u.totp_enabled, u.is_active, u.district_id, u.last_login_at, u.created_at,
		(SELECT count(*) FROM articles a WHERE a.author_id=u.id AND a.status='published' AND a.published_at > now()-interval '30 days')
		FROM staff_users u JOIN roles r ON r.id=u.role_id ORDER BY u.is_active DESC, u.name`)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int64
		var email, name, role string
		var roleID int
		var req, totp, active bool
		var district *int
		var last *time.Time
		var created time.Time
		var n int
		rows.Scan(&id, &email, &name, &roleID, &role, &req, &totp, &active, &district, &last, &created, &n)
		out = append(out, map[string]any{"id": id, "email": email, "name": name, "role_id": roleID, "role_name": role, "require_2fa": req, "totp_enabled": totp,
			"is_active": active, "district_id": district, "last_login_at": last, "created_at": created, "published_30d": n})
	}
	httpx.OK(w, out)
	return nil
}

func (s *Server) saveUser(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Email      string `json:"email"`
		Name       string `json:"name"`
		RoleID     int    `json:"role_id"`
		Password   string `json:"password"`
		IsActive   bool   `json:"is_active"`
		DistrictID *int   `json:"district_id"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if in.Email == "" || strings.TrimSpace(in.Name) == "" || in.RoleID == 0 {
		return httpx.Err(400, "নাম, ইমেইল ও রোল দিন")
	}
	me := auth.FromCtx(r.Context())
	var roleKey string
	s.DB.QueryRow(r.Context(), `SELECT key FROM roles WHERE id=$1`, in.RoleID).Scan(&roleKey)
	if roleKey == "super_admin" && me.RoleKey != "super_admin" {
		return httpx.Err(403, "শুধু সুপার অ্যাডমিন অন্য সুপার অ্যাডমিন তৈরি করতে পারেন")
	}
	id := httpx.ParamInt(r, "id")
	if id == 0 {
		if err := auth.ValidatePassword(in.Password); err != nil {
			return err
		}
		err := s.DB.QueryRow(r.Context(), `INSERT INTO staff_users(email,name,password_hash,role_id,is_active,district_id) VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,
			in.Email, in.Name, auth.HashPassword(in.Password), in.RoleID, in.IsActive, in.DistrictID).Scan(&id)
		if err != nil {
			if strings.Contains(err.Error(), "unique") {
				return httpx.Err(409, "এই ইমেইলে আরেকজন ব্যবহারকারী আছেন")
			}
			return err
		}
	} else {
		if id == me.ID && !in.IsActive {
			return httpx.Err(400, "নিজেকে নিষ্ক্রিয় করা যাবে না")
		}
		if _, err := s.DB.Exec(r.Context(), `UPDATE staff_users SET email=$2, name=$3, role_id=$4, is_active=$5, district_id=$6, updated_at=now() WHERE id=$1`,
			id, in.Email, in.Name, in.RoleID, in.IsActive, in.DistrictID); err != nil {
			return err
		}
		if in.Password != "" {
			if err := auth.ValidatePassword(in.Password); err != nil {
				return err
			}
			s.DB.Exec(r.Context(), `UPDATE staff_users SET password_hash=$2 WHERE id=$1`, id, auth.HashPassword(in.Password))
			s.DB.Exec(r.Context(), `DELETE FROM staff_sessions WHERE user_id=$1`, id)
		}
		if !in.IsActive {
			s.DB.Exec(r.Context(), `DELETE FROM staff_sessions WHERE user_id=$1`, id)
		}
	}
	s.audit(r.Context(), r, "user.save", "user", id, map[string]any{"email": in.Email, "role_id": in.RoleID, "active": in.IsActive})
	httpx.OK(w, map[string]any{"id": id})
	return nil
}

func (s *Server) reset2FA(w http.ResponseWriter, r *http.Request) error {
	id := httpx.ParamInt(r, "id")
	s.DB.Exec(r.Context(), `UPDATE staff_users SET totp_enabled=false, totp_secret=NULL WHERE id=$1`, id)
	s.DB.Exec(r.Context(), `DELETE FROM staff_sessions WHERE user_id=$1`, id)
	s.audit(r.Context(), r, "user.reset_2fa", "user", id, nil)
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

func (s *Server) listRoles(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.DB.Query(r.Context(), `SELECT r.id, r.key, r.name, r.permissions, r.require_2fa, r.is_system, (SELECT count(*) FROM staff_users u WHERE u.role_id=r.id) FROM roles r ORDER BY r.id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, n int
		var key, name string
		var perms []string
		var req, sys bool
		rows.Scan(&id, &key, &name, &perms, &req, &sys, &n)
		out = append(out, map[string]any{"id": id, "key": key, "name": name, "permissions": perms, "require_2fa": req, "is_system": sys, "users": n})
	}
	httpx.OK(w, map[string]any{"roles": out, "permissions": auth.Permissions})
	return nil
}

func (s *Server) saveRole(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Name        string   `json:"name"`
		Key         string   `json:"key"`
		Permissions []string `json:"permissions"`
		Require2FA  bool     `json:"require_2fa"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	valid := map[string]bool{}
	for _, p := range auth.Permissions {
		valid[p.Key] = true
	}
	perms := []string{}
	for _, p := range in.Permissions {
		if valid[p] {
			perms = append(perms, p)
		}
	}
	id := httpx.ParamInt(r, "id")
	if id == 0 {
		key := trimOr(in.Key, fmt.Sprintf("custom_%d", time.Now().Unix()))
		s.DB.QueryRow(r.Context(), `INSERT INTO roles(key,name,permissions,require_2fa) VALUES($1,$2,$3,$4) RETURNING id`, key, in.Name, perms, in.Require2FA).Scan(&id)
	} else {
		var key string
		s.DB.QueryRow(r.Context(), `SELECT key FROM roles WHERE id=$1`, id).Scan(&key)
		if key == "super_admin" {
			perms = auth.AllPermKeys() // super admin always keeps every permission
			in.Require2FA = true
		}
		s.DB.Exec(r.Context(), `UPDATE roles SET name=$2, permissions=$3, require_2fa=$4 WHERE id=$1`, id, in.Name, perms, in.Require2FA)
	}
	s.audit(r.Context(), r, "role.save", "role", id, in)
	httpx.OK(w, map[string]any{"id": id})
	return nil
}

// ───────── Settings ─────────

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) error {
	httpx.OK(w, map[string]any{"schema": settings.Schema, "values": s.Settings.AdminView(r.Context())})
	return nil
}

func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) error {
	var in map[string]any
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	u := auth.FromCtx(r.Context())
	changed, err := s.Settings.Update(r.Context(), in, u.ID)
	if err != nil {
		return httpx.Err(400, err.Error())
	}
	s.audit(r.Context(), r, "settings.update", "settings", "", map[string]any{"keys": changed}) // values are never logged
	s.Cache.Bump(r.Context())
	events.EmitPool(r.Context(), s.DB, events.Event{Type: "settings.changed", Tags: []string{"layout", "home", "widgets"}})
	httpx.OK(w, map[string]any{"changed": changed, "values": s.Settings.AdminView(r.Context())})
	return nil
}

// testIntegration checks a saved API key against the provider.
func (s *Server) testIntegration(w http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	svc := chi.URLParam(r, "service")
	var req *http.Request
	switch svc {
	case "smtp":
		to := auth.FromCtx(ctx).Email
		if err := mailer.Send(ctx, s.mailConfig(ctx), to, s.Settings.String(ctx, "site_name")+": পরীক্ষামূলক ইমেইল", "<p>SMTP সেটিংস ঠিক আছে।</p>"); err != nil {
			httpx.OK(w, map[string]any{"ok": false, "message": "ইমেইল পাঠানো যায়নি: " + err.Error()})
			return nil
		}
		httpx.OK(w, map[string]any{"ok": true, "message": to + " ঠিকানায় পরীক্ষামূলক ইমেইল পাঠানো হয়েছে"})
		return nil
	case "openai":
		key := s.Settings.String(ctx, "openai_api_key")
		if key == "" {
			return httpx.Err(400, "OpenAI API key দেওয়া হয়নি")
		}
		base := strings.TrimRight(trimOr(s.Settings.String(ctx, "openai_base_url"), "https://api.openai.com/v1"), "/")
		req, _ = http.NewRequestWithContext(ctx, "GET", base+"/models", nil)
		req.Header.Set("Authorization", "Bearer "+key)
	case "cloudflare":
		zone, tok := s.Settings.String(ctx, "cf_zone_id"), s.Settings.String(ctx, "cf_api_token")
		if zone == "" || tok == "" {
			return httpx.Err(400, "Zone ID ও API token দিন")
		}
		req, _ = http.NewRequestWithContext(ctx, "GET", "https://api.cloudflare.com/client/v4/zones/"+zone, nil)
		req.Header.Set("Authorization", "Bearer "+tok)
	case "weather":
		key := s.Settings.String(ctx, "weather_api_key")
		if key == "" {
			req, _ = http.NewRequestWithContext(ctx, "GET", "https://api.open-meteo.com/v1/forecast?latitude=23.81&longitude=90.41&current=temperature_2m", nil)
		} else {
			req, _ = http.NewRequestWithContext(ctx, "GET", "https://api.openweathermap.org/data/2.5/weather?q=Dhaka&appid="+key, nil)
		}
	default:
		return httpx.Err(400, "এই সেবার পরীক্ষা নেই")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		httpx.OK(w, map[string]any{"ok": false, "message": "সংযোগ ব্যর্থ: " + err.Error()})
		return nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
	if resp.StatusCode >= 300 {
		httpx.OK(w, map[string]any{"ok": false, "message": fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(body))})
		return nil
	}
	httpx.OK(w, map[string]any{"ok": true, "message": "সংযোগ সফল"})
	return nil
}

func (s *Server) listAudit(w http.ResponseWriter, r *http.Request) error {
	page := httpx.QueryInt(r, "page", 1)
	rows, err := s.DB.Query(r.Context(), `SELECT l.id, coalesce(u.name,'সিস্টেম'), l.action, coalesce(l.entity,''), coalesce(l.entity_id,''), coalesce(l.ip,''), l.created_at
		FROM audit_logs l LEFT JOIN staff_users u ON u.id=l.user_id ORDER BY l.id DESC LIMIT 100 OFFSET $1`, (page-1)*100)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int64
		var user, action, entity, eid, ip string
		var at time.Time
		rows.Scan(&id, &user, &action, &entity, &eid, &ip, &at)
		out = append(out, map[string]any{"id": id, "user": user, "action": action, "entity": entity, "entity_id": eid, "ip": ip, "created_at": at})
	}
	httpx.OK(w, out)
	return nil
}

// ───────── Dashboard & lookups ─────────

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var publishedToday, review, scheduled, drafts int
	var viewsToday int64
	s.DB.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM articles WHERE status='published' AND published_at::date = (now() AT TIME ZONE 'Asia/Dhaka')::date),
		(SELECT count(*) FROM articles WHERE status='review'),
		(SELECT count(*) FROM articles WHERE status='scheduled'),
		(SELECT count(*) FROM articles WHERE status='draft'),
		(SELECT coalesce(sum(views),0) FROM article_stats_daily WHERE day = (now() AT TIME ZONE 'Asia/Dhaka')::date)`).Scan(&publishedToday, &review, &scheduled, &drafts, &viewsToday)
	// Readers in the last 5 minutes come from Redis minute buckets written by /view.
	rdb := s.Cache.Redis()
	now := time.Now().Unix() / 60
	live := int64(0)
	perMinute := []int64{}
	for i := int64(59); i >= 0; i-- {
		n, _ := rdb.Get(ctx, fmt.Sprintf("views:min:%d", now-i)).Int64()
		perMinute = append(perMinute, n)
		if i < 5 {
			live += n
		}
	}
	top := []map[string]any{}
	rows, _ := s.DB.Query(ctx, `SELECT a.id, a.headline, d.views FROM article_stats_daily d JOIN articles a ON a.id=d.article_id
		WHERE d.day=(now() AT TIME ZONE 'Asia/Dhaka')::date ORDER BY d.views DESC LIMIT 5`)
	for rows.Next() {
		var id, v int64
		var h string
		rows.Scan(&id, &h, &v)
		top = append(top, map[string]any{"id": id, "headline": h, "views": v})
	}
	rows.Close()
	queue := []map[string]any{}
	rows, _ = s.DB.Query(ctx, `SELECT a.id, a.headline, coalesce(u.name,''), a.updated_at FROM articles a LEFT JOIN staff_users u ON u.id=a.author_id WHERE a.status='review' ORDER BY a.updated_at LIMIT 8`)
	for rows.Next() {
		var id int64
		var h, by string
		var at time.Time
		rows.Scan(&id, &h, &by, &at)
		queue = append(queue, map[string]any{"id": id, "headline": h, "author": by, "updated_at": at})
	}
	rows.Close()
	httpx.OK(w, map[string]any{"live_readers": live, "views_today": viewsToday, "published_today": publishedToday, "review": review,
		"scheduled": scheduled, "drafts": drafts, "per_minute": perMinute, "top": top, "review_queue": queue,
		"ai_enabled": s.Settings.String(ctx, "openai_api_key") != ""})
	return nil
}

func (s *Server) lookups(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	secs, _ := s.sections(ctx, false)
	rows, _ := s.DB.Query(ctx, `SELECT id, slug, name, kind FROM tags WHERE kind IN ('event','topic') ORDER BY created_at DESC LIMIT 100`)
	events := []TagRef{}
	for rows.Next() {
		var t TagRef
		rows.Scan(&t.ID, &t.Slug, &t.Name, &t.Kind)
		events = append(events, t)
	}
	rows.Close()
	roles := []map[string]any{}
	rows, _ = s.DB.Query(ctx, `SELECT id, name FROM roles ORDER BY id`)
	for rows.Next() {
		var id int
		var n string
		rows.Scan(&id, &n)
		roles = append(roles, map[string]any{"id": id, "name": n})
	}
	rows.Close()
	httpx.OK(w, map[string]any{"sections": secs, "events": events, "roles": roles, "ad_slots": AdSlots, "block_types": BlockTypes,
		"ai_helpers": s.Settings.Bool(ctx, "ai_cms_helpers") && s.Settings.String(ctx, "openai_api_key") != "",
		"article_types": []map[string]string{{"value": "news", "label": "খবর"}, {"value": "opinion", "label": "মতামত"}, {"value": "editorial", "label": "সম্পাদকীয়"},
			{"value": "live", "label": "লাইভ"}, {"value": "video", "label": "ভিডিও"}, {"value": "photo", "label": "ফটো স্টোরি"}, {"value": "podcast", "label": "পডকাস্ট"}},
		"report_types": []string{"মাঠপর্যায়ের প্রতিবেদন", "বিশ্লেষণ", "সংবাদ বিজ্ঞপ্তি নির্ভর", "সংবাদ সংস্থা", "অনুসন্ধানী প্রতিবেদন", "মতামত"}})
	return nil
}
