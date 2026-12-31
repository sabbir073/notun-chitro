package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/sabbir073/notun-chitro/apps/api/internal/auth"
	"github.com/sabbir073/notun-chitro/apps/api/internal/bangla"
	"github.com/sabbir073/notun-chitro/apps/api/internal/httpx"
	"github.com/sabbir073/notun-chitro/apps/api/internal/settings"
)

func (s *Server) ttl(ctx context.Context) time.Duration {
	return time.Duration(max0(s.Settings.Int(ctx, "cache_api_seconds"), 120)) * time.Second
}

// cached serves JSON from the Redis layer (layer 3), building it once on miss.
func (s *Server) cached(w http.ResponseWriter, r *http.Request, key string, fn func(ctx context.Context) (any, error)) error {
	ctx := r.Context()
	b, err := s.Cache.Remember(ctx, key, s.ttl(ctx), func() (any, error) { return fn(context.WithoutCancel(ctx)) })
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=0, s-maxage=30, stale-while-revalidate=300")
	w.Write(b)
	return nil
}

func (s *Server) pubBootstrap(w http.ResponseWriter, r *http.Request) error {
	return s.cached(w, r, "bootstrap", func(ctx context.Context) (any, error) {
		pub := s.Settings.Public(ctx)
		// Resolve media-library settings (logo, favicon…) to object keys.
		for _, g := range settings.Schema {
			for _, f := range g.Fields {
				if f.Type != settings.TMedia || !f.Public {
					continue
				}
				if id, ok := pub[f.Key].(float64); ok && id > 0 {
					var key string
					if s.DB.QueryRow(ctx, `SELECT object_key FROM media WHERE id=$1`, int64(id)).Scan(&key) == nil {
						pub[strings.TrimSuffix(f.Key, "_media_id")+"_key"] = key
					}
				}
			}
		}
		out := map[string]any{"settings": pub}
		menus := map[string]any{}
		rows, _ := s.DB.Query(ctx, `SELECT key FROM menus`)
		keys := []string{}
		for rows.Next() {
			var k string
			rows.Scan(&k)
			keys = append(keys, k)
		}
		rows.Close()
		for _, k := range keys {
			if m, err := s.loadMenu(ctx, k, true); err == nil {
				menus[k] = m.Items
			}
		}
		out["menus"] = menus
		secs, _ := s.sections(ctx, true)
		out["sections"] = secs
		br, _ := s.breakingList(ctx, true)
		out["breaking"] = br
		trows, _ := s.DB.Query(ctx, `SELECT id, slug, name, kind FROM tags WHERE is_trending ORDER BY trending_sort, id LIMIT 12`)
		trending := []TagRef{}
		for trows.Next() {
			var t TagRef
			trows.Scan(&t.ID, &t.Slug, &t.Name, &t.Kind)
			trending = append(trending, t)
		}
		trows.Close()
		out["trending"] = trending
		ads, _ := s.ads(ctx, true)
		pubAds := map[string][]Ad{}
		if s.Settings.Bool(ctx, "ads_enabled") {
			for _, a := range ads {
				a.Impressions, a.Clicks = 0, 0
				pubAds[a.Slot] = append(pubAds[a.Slot], a)
			}
		}
		out["ads"] = pubAds
		out["widgets"] = s.widgetValues(ctx)
		return out, nil
	})
}

func (s *Server) widgetValues(ctx context.Context) map[string]any {
	vals := map[string]any{}
	rows, err := s.DB.Query(ctx, `SELECT key, data, fetched_at FROM widget_data`)
	if err != nil {
		return vals
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var d map[string]any
		var at time.Time
		rows.Scan(&k, &d, &at)
		if d != nil {
			d["updated_at"] = at
		}
		vals[k] = d
	}
	return vals
}

func (s *Server) pubWidgets(w http.ResponseWriter, r *http.Request) error {
	return s.cached(w, r, "widgets", func(ctx context.Context) (any, error) { return s.widgetValues(ctx), nil })
}

func (s *Server) pubHome(w http.ResponseWriter, r *http.Request) error {
	return s.cached(w, r, "home", s.resolveHome)
}

func (s *Server) pubLatest(w http.ResponseWriter, r *http.Request) error {
	page := httpx.QueryInt(r, "page", 1)
	per := min(httpx.QueryInt(r, "per", 20), 50)
	typ := r.URL.Query().Get("type")
	switch typ {
	case "", "video", "photo", "podcast", "opinion", "live", "shorts":
	default:
		return httpx.ErrNotFound
	}
	return s.cached(w, r, fmt.Sprintf("latest:%s:%d:%d", typ, page, per), func(ctx context.Context) (any, error) {
		var items []Card
		var err error
		isShort := `coalesce((a.transparency->>'is_short')::bool,false)`
		switch typ {
		case "":
			items, err = s.latestCards(ctx, 0, per, (page-1)*per, nil)
		case "shorts":
			items, err = s.cards(ctx, published+` AND a.type='video' AND `+isShort+` ORDER BY a.published_at DESC LIMIT $1 OFFSET $2`, per, (page-1)*per)
		case "video":
			items, err = s.cards(ctx, published+` AND a.type='video' AND NOT `+isShort+` ORDER BY a.published_at DESC LIMIT $1 OFFSET $2`, per, (page-1)*per)
		case "opinion":
			items, err = s.cards(ctx, published+` AND a.type IN ('opinion','editorial') ORDER BY a.published_at DESC LIMIT $1 OFFSET $2`, per, (page-1)*per)
		default:
			items, err = s.cards(ctx, published+` AND a.type=$3 ORDER BY a.published_at DESC LIMIT $1 OFFSET $2`, per, (page-1)*per, typ)
		}
		return map[string]any{"items": items, "page": page, "has_more": len(items) == per}, err
	})
}

func (s *Server) pubPopular(w http.ResponseWriter, r *http.Request) error {
	return s.cached(w, r, "popular", func(ctx context.Context) (any, error) {
		return s.popularCards(ctx, 48, 10)
	})
}

func (s *Server) pubSection(w http.ResponseWriter, r *http.Request) error {
	slug := chi.URLParam(r, "slug")
	page := httpx.QueryInt(r, "page", 1)
	return s.cached(w, r, fmt.Sprintf("section:%s:%d", slug, page), func(ctx context.Context) (any, error) {
		var sec Section
		err := s.DB.QueryRow(ctx, `SELECT id, parent_id, slug, name, description, seo_title, seo_desc, color, sort, is_active, 0 FROM sections WHERE slug=$1 AND is_active`, slug).
			Scan(&sec.ID, &sec.ParentID, &sec.Slug, &sec.Name, &sec.Description, &sec.SEOTitle, &sec.SEODesc, &sec.Color, &sec.Sort, &sec.IsActive, &sec.Articles)
		if err != nil {
			return nil, httpx.ErrNotFound
		}
		per := 24
		items, err := s.latestCards(ctx, sec.ID, per, (page-1)*per, nil)
		if err != nil {
			return nil, err
		}
		children := []SectionRef{}
		rows, _ := s.DB.Query(ctx, `SELECT id, slug, name FROM sections WHERE parent_id=$1 AND is_active ORDER BY sort`, sec.ID)
		for rows.Next() {
			var c SectionRef
			rows.Scan(&c.ID, &c.Slug, &c.Name)
			children = append(children, c)
		}
		rows.Close()
		var parent *SectionRef
		if sec.ParentID != nil {
			parent = s.sectionRef(ctx, *sec.ParentID)
		}
		popular, _ := s.cards(ctx, published+` AND a.primary_section_id=$1 AND a.published_at > now()-interval '7 days' ORDER BY a.view_count DESC LIMIT 5`, sec.ID)
		return map[string]any{"section": sec, "parent": parent, "children": children, "items": items, "page": page, "has_more": len(items) == per, "popular": popular}, nil
	})
}

func (s *Server) pubArticle(w http.ResponseWriter, r *http.Request) error {
	id := httpx.ParamInt(r, "id")
	return s.cached(w, r, "article:"+strconv.FormatInt(id, 10), func(ctx context.Context) (any, error) {
		a, err := s.loadArticle(ctx, id)
		if err != nil || a.Status != "published" || a.PublishedAt == nil || a.PublishedAt.After(time.Now()) {
			return nil, httpx.ErrNotFound
		}
		// Hide internal fields.
		a.Body, a.LockedBy, a.LockedByName, a.LockedAt, a.AuthorID, a.AuthorName = nil, nil, "", nil, nil, ""
		corrections := []map[string]any{}
		rows, _ := s.DB.Query(ctx, `SELECT note, created_at FROM corrections WHERE article_id=$1 ORDER BY created_at`, id)
		for rows.Next() {
			var n string
			var at time.Time
			rows.Scan(&n, &at)
			corrections = append(corrections, map[string]any{"note": n, "created_at": at})
		}
		rows.Close()
		related := []Card{}
		if len(a.TagIDs) > 0 {
			related, _ = s.cards(ctx, published+` AND a.id<>$1 AND EXISTS (SELECT 1 FROM article_tags x WHERE x.article_id=a.id AND x.tag_id = ANY($2)) ORDER BY a.published_at DESC LIMIT 4`, id, a.TagIDs)
		}
		if len(related) < 4 && a.PrimarySectionID != nil {
			excl := []int64{id}
			for _, c := range related {
				excl = append(excl, c.ID)
			}
			more, _ := s.latestCards(ctx, *a.PrimarySectionID, 4-len(related), 0, excl)
			related = append(related, more...)
		}
		var timeline []Card
		var event *TagRef
		for _, t := range a.Tags {
			if t.Kind == "event" {
				tt := t
				event = &tt
				timeline, _ = s.cards(ctx, published+` AND EXISTS (SELECT 1 FROM article_tags x WHERE x.article_id=a.id AND x.tag_id=$1) ORDER BY a.published_at DESC LIMIT 6`, t.ID)
				break
			}
		}
		var next *Card
		if a.PrimarySectionID != nil {
			n, _ := s.cards(ctx, published+` AND a.primary_section_id=$1 AND a.published_at < $2 ORDER BY a.published_at DESC LIMIT 1`, *a.PrimarySectionID, a.PublishedAt)
			if len(n) > 0 {
				next = &n[0]
			}
		}
		latest, _ := s.latestCards(ctx, 0, 5, 0, []int64{id})
		popular, _ := s.popularCards(ctx, 48, 5)
		var comments int
		s.DB.QueryRow(ctx, `SELECT count(*) FROM comments WHERE article_id=$1 AND status='approved'`, id).Scan(&comments)
		return map[string]any{"article": a, "corrections": corrections, "related": related, "event": event, "timeline": timeline,
			"next": next, "latest": latest, "popular": popular, "comment_count": comments}, nil
	})
}

func (s *Server) pubLive(w http.ResponseWriter, r *http.Request) error {
	id := httpx.ParamInt(r, "id")
	return s.cached(w, r, "live:"+strconv.FormatInt(id, 10), func(ctx context.Context) (any, error) {
		return s.liveUpdates(ctx, id)
	})
}

func (s *Server) pubComments(w http.ResponseWriter, r *http.Request) error {
	id := httpx.ParamInt(r, "id")
	return s.cached(w, r, "comments:"+strconv.FormatInt(id, 10), func(ctx context.Context) (any, error) {
		rows, err := s.DB.Query(ctx, `SELECT id, parent_id, name, body, likes, created_at FROM comments WHERE article_id=$1 AND status='approved' ORDER BY created_at DESC LIMIT 200`, id)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := []map[string]any{}
		for rows.Next() {
			var cid int64
			var pid *int64
			var name, body string
			var likes int
			var at time.Time
			rows.Scan(&cid, &pid, &name, &body, &likes, &at)
			out = append(out, map[string]any{"id": cid, "parent_id": pid, "name": name, "body": body, "likes": likes, "created_at": at})
		}
		return out, nil
	})
}

func (s *Server) pubPostComment(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if !s.Settings.Bool(ctx, "f_comments") {
		return httpx.Err(403, "মন্তব্য বন্ধ আছে")
	}
	id := httpx.ParamInt(r, "id")
	var in struct {
		Name     string `json:"name"`
		Body     string `json:"body"`
		ParentID *int64 `json:"parent_id"`
		Website  string `json:"website"` // honeypot
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.Website != "" {
		httpx.OK(w, map[string]any{"ok": true, "status": "pending"})
		return nil
	}
	in.Name, in.Body = strings.TrimSpace(in.Name), strings.TrimSpace(in.Body)
	if in.Name == "" || utf8.RuneCountInString(in.Body) < 2 || utf8.RuneCountInString(in.Body) > 2000 || utf8.RuneCountInString(in.Name) > 60 {
		return httpx.Err(400, "নাম ও মন্তব্য (২০০০ অক্ষরের মধ্যে) লিখুন")
	}
	ip := auth.ClientIP(r)
	rl := fmt.Sprintf("rl:comment:%s", ip)
	if n, _ := s.Cache.Redis().Incr(ctx, rl).Result(); n == 1 {
		s.Cache.Redis().Expire(ctx, rl, 10*time.Minute)
	} else if n > 5 {
		return httpx.Err(429, "অনেক বেশি মন্তব্য। কিছুক্ষণ পরে চেষ্টা করুন।")
	}
	var enabled bool
	if err := s.DB.QueryRow(ctx, `SELECT comments_enabled FROM articles WHERE id=$1 AND status='published'`, id).Scan(&enabled); err != nil || !enabled {
		return httpx.Err(403, "এই খবরে মন্তব্য বন্ধ")
	}
	risk := float32(0)
	lower := strings.ToLower(in.Body)
	for _, wd := range strings.Split(s.Settings.String(ctx, "comments_banned_words"), "\n") {
		if wd = strings.TrimSpace(strings.ToLower(wd)); wd != "" && strings.Contains(lower, wd) {
			risk += 0.5
		}
	}
	if strings.Count(lower, "http") > 0 {
		risk += 0.3
	}
	status := "pending"
	if s.Settings.String(ctx, "comments_mode") == "post" && risk < 0.5 {
		status = "approved"
	}
	var rid *int64
	if rd := s.reader(r); rd != nil {
		rid = &rd.ID
		in.Name = rd.Name
	}
	var cid int64
	if err := s.DB.QueryRow(ctx, `INSERT INTO comments(article_id,parent_id,reader_id,name,body,status,risk_score,ip) VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		id, in.ParentID, rid, in.Name, in.Body, status, risk, ip).Scan(&cid); err != nil {
		return httpx.Err(400, "মন্তব্য সংরক্ষণ করা যায়নি")
	}
	go s.scoreComment(cid, in.Body)
	if status == "approved" {
		s.Cache.Bump(ctx)
	}
	httpx.OK(w, map[string]any{"ok": true, "status": status})
	return nil
}

// pubView counts a page view in Redis; the worker flushes counters to Postgres.
func (s *Server) pubView(w http.ResponseWriter, r *http.Request) error {
	id := httpx.ParamInt(r, "id")
	if id <= 0 {
		return nil
	}
	ctx := r.Context()
	rdb := s.Cache.Redis()
	pipe := rdb.Pipeline()
	pipe.HIncrBy(ctx, "views:pending", strconv.FormatInt(id, 10), 1)
	mk := fmt.Sprintf("views:min:%d", time.Now().Unix()/60)
	pipe.Incr(ctx, mk)
	pipe.Expire(ctx, mk, 2*time.Hour)
	pipe.Exec(ctx)
	// Optional details for first-party stats: {"p": path, "r": referrer, "s": session}.
	var ev rawEvent
	if body, _ := io.ReadAll(io.LimitReader(r.Body, 4<<10)); len(body) > 0 && json.Unmarshal(body, &ev) == nil {
		ev.T, ev.A = "view", id
		s.enqueueEvents(r, []rawEvent{ev})
	}
	if _, err := r.Cookie(readerCookie); err == nil {
		if rd := s.reader(r); rd != nil {
			s.DB.Exec(ctx, `INSERT INTO reader_history(reader_id,article_id) VALUES($1,$2) ON CONFLICT (reader_id,article_id) DO UPDATE SET read_at=now()`, rd.ID, id)
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(204)
	return nil
}

func (s *Server) pubTag(w http.ResponseWriter, r *http.Request) error {
	slug := chi.URLParam(r, "slug")
	page := httpx.QueryInt(r, "page", 1)
	return s.cached(w, r, fmt.Sprintf("tag:%s:%d", slug, page), func(ctx context.Context) (any, error) {
		var t Tag
		if err := s.DB.QueryRow(ctx, `SELECT id, slug, name, kind, intro, cover_media_id FROM tags WHERE slug=$1`, slug).Scan(&t.ID, &t.Slug, &t.Name, &t.Kind, &t.Intro, &t.CoverMediaID); err != nil {
			return nil, httpx.ErrNotFound
		}
		per := 24
		order := "DESC"
		if t.Kind == "event" && r.URL.Query().Get("order") == "asc" {
			order = "ASC"
		}
		items, err := s.cards(ctx, published+` AND EXISTS (SELECT 1 FROM article_tags x WHERE x.article_id=a.id AND x.tag_id=$1) ORDER BY a.published_at `+order+` LIMIT $2 OFFSET $3`, t.ID, per, (page-1)*per)
		return map[string]any{"tag": t, "items": items, "page": page, "has_more": len(items) == per}, err
	})
}

func (s *Server) pubSearch(w http.ResponseWriter, r *http.Request) error {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(q) < 2 {
		httpx.OK(w, map[string]any{"items": []Card{}, "total": 0})
		return nil
	}
	if utf8.RuneCountInString(q) > 100 {
		q = string([]rune(q)[:100])
	}
	page := httpx.QueryInt(r, "page", 1)
	section := r.URL.Query().Get("section")
	return s.cached(w, r, fmt.Sprintf("search:%s:%s:%d", q, section, page), func(ctx context.Context) (any, error) {
		per := 20
		args := []any{q, per, (page - 1) * per}
		extra := ""
		if section != "" {
			args = append(args, section)
			extra = ` AND s.slug=$4`
		}
		items, err := s.cards(ctx, published+` AND (a.search_tsv @@ plainto_tsquery('simple', $1) OR a.headline ILIKE '%' || $1 || '%')`+extra+`
			ORDER BY (a.headline ILIKE '%' || $1 || '%') DESC, ts_rank(a.search_tsv, plainto_tsquery('simple', $1)) DESC, a.published_at DESC LIMIT $2 OFFSET $3`, args...)
		return map[string]any{"items": items, "page": page, "has_more": len(items) == per, "q": q}, err
	})
}

func (s *Server) pubLocations(w http.ResponseWriter, r *http.Request) error {
	return s.cached(w, r, "locations", func(ctx context.Context) (any, error) { return s.locTree(ctx) })
}

func (s *Server) pubLocation(w http.ResponseWriter, r *http.Request) error {
	level, slug := chi.URLParam(r, "level"), chi.URLParam(r, "slug")
	page := httpx.QueryInt(r, "page", 1)
	return s.cached(w, r, fmt.Sprintf("loc:%s:%s:%d", level, slug, page), func(ctx context.Context) (any, error) {
		var id int
		var name, col string
		var parent any
		switch level {
		case "division":
			col = "division_id"
			if err := s.DB.QueryRow(ctx, `SELECT id, name_bn FROM divisions WHERE slug=$1`, slug).Scan(&id, &name); err != nil {
				return nil, httpx.ErrNotFound
			}
		case "district":
			col = "district_id"
			var dvName, dvSlug string
			if err := s.DB.QueryRow(ctx, `SELECT d.id, d.name_bn, dv.name_bn, dv.slug FROM districts d JOIN divisions dv ON dv.id=d.division_id WHERE d.slug=$1`, slug).Scan(&id, &name, &dvName, &dvSlug); err != nil {
				return nil, httpx.ErrNotFound
			}
			parent = map[string]string{"name": dvName, "slug": dvSlug, "level": "division"}
		case "upazila":
			col = "upazila_id"
			n, _ := strconv.Atoi(slug)
			var dName, dSlug string
			if err := s.DB.QueryRow(ctx, `SELECT u.id, u.name_bn, d.name_bn, d.slug FROM upazilas u JOIN districts d ON d.id=u.district_id WHERE u.id=$1`, n).Scan(&id, &name, &dName, &dSlug); err != nil {
				return nil, httpx.ErrNotFound
			}
			parent = map[string]string{"name": dName, "slug": dSlug, "level": "district"}
		default:
			return nil, httpx.ErrNotFound
		}
		per := 24
		items, err := s.cards(ctx, published+` AND EXISTS (SELECT 1 FROM article_locations l WHERE l.article_id=a.id AND l.`+col+`=$1) ORDER BY a.published_at DESC LIMIT $2 OFFSET $3`, id, per, (page-1)*per)
		return map[string]any{"level": level, "id": id, "name": name, "parent": parent, "items": items, "page": page, "has_more": len(items) == per}, err
	})
}

// pubDistrictFeed returns stories for the reader's upazila or district. When a
// place has no stories yet it widens to the district, then the division, so
// the block is never empty; "scope" tells the page what it is showing.
func (s *Server) pubDistrictFeed(w http.ResponseWriter, r *http.Request) error {
	did, _ := strconv.Atoi(r.URL.Query().Get("district"))
	uid, _ := strconv.Atoi(r.URL.Query().Get("upazila"))
	return s.cached(w, r, fmt.Sprintf("dfeed2:%d:%d", did, uid), func(ctx context.Context) (any, error) {
		type try struct {
			scope, col string
			id         int
		}
		tries := []try{}
		if uid > 0 {
			tries = append(tries, try{"upazila", "upazila_id", uid})
		}
		if did > 0 {
			tries = append(tries, try{"district", "district_id", did})
			var div int
			s.DB.QueryRow(ctx, `SELECT division_id FROM districts WHERE id=$1`, did).Scan(&div)
			if div > 0 {
				tries = append(tries, try{"division", "division_id", div})
			}
		}
		for _, t := range tries {
			items, err := s.cards(ctx, published+` AND EXISTS (SELECT 1 FROM article_locations l WHERE l.article_id=a.id AND l.`+t.col+`=$1) ORDER BY a.published_at DESC LIMIT 8`, t.id)
			if err != nil {
				return nil, err
			}
			if len(items) > 0 {
				return map[string]any{"scope": t.scope, "items": items}, nil
			}
		}
		items := []Card{}
		var sid int
		if s.DB.QueryRow(ctx, `SELECT id FROM sections WHERE slug='country'`).Scan(&sid) == nil {
			items, _ = s.latestCards(ctx, sid, 8, 0, nil)
		}
		return map[string]any{"scope": "country", "items": items}, nil
	})
}

func (s *Server) pubPage(w http.ResponseWriter, r *http.Request) error {
	slug := chi.URLParam(r, "slug")
	return s.cached(w, r, "page:"+slug, func(ctx context.Context) (any, error) {
		var p Page
		if err := s.DB.QueryRow(ctx, `SELECT id, slug, title, body_html, seo_desc, is_active, updated_at FROM pages WHERE slug=$1 AND is_active`, slug).
			Scan(&p.ID, &p.Slug, &p.Title, &p.BodyHTML, &p.SEODesc, &p.IsActive, &p.UpdatedAt); err != nil {
			return nil, httpx.ErrNotFound
		}
		return p, nil
	})
}

func (s *Server) pubPoll(w http.ResponseWriter, r *http.Request) error {
	id := httpx.ParamInt(r, "id")
	p, err := s.loadPoll(r.Context(), id)
	if err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "public, max-age=15")
	httpx.OK(w, p)
	return nil
}

func (s *Server) pubVote(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	pid := httpx.ParamInt(r, "id")
	var in struct {
		OptionID int64 `json:"option_id"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	key := fmt.Sprintf("poll:%d:ip:%s", pid, auth.ClientIP(r))
	ok, _ := s.Cache.Redis().SetNX(ctx, key, 1, 24*time.Hour).Result()
	if !ok {
		return httpx.Err(409, "আপনি ইতিমধ্যে ভোট দিয়েছেন")
	}
	tag, err := s.DB.Exec(ctx, `UPDATE poll_options o SET votes=votes+1 FROM polls p WHERE o.id=$1 AND o.poll_id=$2 AND p.id=o.poll_id AND p.is_active AND (p.ends_at IS NULL OR p.ends_at > now())`, in.OptionID, pid)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		s.Cache.Redis().Del(ctx, key)
		return httpx.Err(400, "ভোট গ্রহণ বন্ধ")
	}
	p, _ := s.loadPoll(ctx, pid)
	httpx.OK(w, p)
	return nil
}

func (s *Server) pubAdClick(w http.ResponseWriter, r *http.Request) {
	id := httpx.ParamInt(r, "id")
	var url string
	if s.DB.QueryRow(r.Context(), `UPDATE ads SET clicks=clicks+1 WHERE id=$1 RETURNING target_url`, id).Scan(&url) != nil || !strings.HasPrefix(url, "http") {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, url, http.StatusFound)
}

type SitemapEntry struct {
	ID          int64     `json:"id"`
	Slug        string    `json:"slug"`
	Section     string    `json:"section"`
	Headline    string    `json:"headline"`
	PublishedAt time.Time `json:"published_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Image       string    `json:"image,omitempty"`
}

func (s *Server) sitemapRows(ctx context.Context, where string, args ...any) ([]SitemapEntry, error) {
	rows, err := s.DB.Query(ctx, `SELECT a.id, a.slug, coalesce(s.slug,'news'), a.headline, a.published_at, a.updated_at, coalesce(m.object_key,'')
		FROM articles a LEFT JOIN sections s ON s.id=a.primary_section_id LEFT JOIN media m ON m.id=a.featured_media_id WHERE `+published+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SitemapEntry{}
	for rows.Next() {
		var e SitemapEntry
		rows.Scan(&e.ID, &e.Slug, &e.Section, &e.Headline, &e.PublishedAt, &e.UpdatedAt, &e.Image)
		out = append(out, e)
	}
	return out, nil
}

func (s *Server) pubSitemapNews(w http.ResponseWriter, r *http.Request) error {
	return s.cached(w, r, "sitemap:news", func(ctx context.Context) (any, error) {
		return s.sitemapRows(ctx, ` AND a.published_at > now() - interval '48 hours' ORDER BY a.published_at DESC LIMIT 1000`)
	})
}

// pubLegacy finds the new address of a story from the old WordPress site, by its old slug or ?p= number.
func (s *Server) pubLegacy(w http.ResponseWriter, r *http.Request) error {
	slug := bangla.JoinNukta(strings.Trim(r.URL.Query().Get("slug"), "/"))
	wpID := httpx.QueryInt(r, "p", 0)
	var id int64
	var sec, name string
	err := s.DB.QueryRow(r.Context(), `SELECT a.id, coalesce(s.slug,'news'), a.slug FROM legacy_articles l JOIN articles a ON a.id=l.article_id
		LEFT JOIN sections s ON s.id=a.primary_section_id WHERE (($1 <> '' AND l.slug=$1) OR ($2 > 0 AND l.wp_id=$2)) AND `+published+` ORDER BY l.wp_id DESC LIMIT 1`, slug, wpID).Scan(&id, &sec, &name)
	if err != nil {
		return httpx.ErrNotFound
	}
	httpx.OK(w, map[string]string{"path": fmt.Sprintf("/%s/%d/%s", sec, id, name)})
	return nil
}

func (s *Server) pubSitemapArticles(w http.ResponseWriter, r *http.Request) error {
	month := r.URL.Query().Get("month") // YYYY-MM
	if month == "" {
		// list of months that have content
		return s.cached(w, r, "sitemap:months", func(ctx context.Context) (any, error) {
			rows, err := s.DB.Query(ctx, `SELECT to_char(date_trunc('month', published_at), 'YYYY-MM'), max(updated_at) FROM articles a WHERE `+published+` GROUP BY 1 ORDER BY 1 DESC`)
			if err != nil {
				return nil, err
			}
			defer rows.Close()
			out := []map[string]any{}
			for rows.Next() {
				var m string
				var at time.Time
				rows.Scan(&m, &at)
				out = append(out, map[string]any{"month": m, "lastmod": at})
			}
			return out, nil
		})
	}
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return httpx.ErrNotFound
	}
	return s.cached(w, r, "sitemap:"+month, func(ctx context.Context) (any, error) {
		return s.sitemapRows(ctx, ` AND a.published_at >= $1 AND a.published_at < $2 ORDER BY a.published_at DESC LIMIT 50000`, t, t.AddDate(0, 1, 0))
	})
}

func (s *Server) pubArchive(w http.ResponseWriter, r *http.Request) error {
	date := r.URL.Query().Get("date")
	d, err := time.ParseInLocation("2006-01-02", date, dhaka)
	if err != nil {
		d = time.Now().In(dhaka)
		d = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, dhaka)
	}
	return s.cached(w, r, "archive:"+d.Format("2006-01-02"), func(ctx context.Context) (any, error) {
		items, err := s.cards(ctx, published+` AND a.published_at >= $1 AND a.published_at < $2 ORDER BY a.published_at DESC LIMIT 300`, d, d.AddDate(0, 0, 1))
		return map[string]any{"date": d.Format("2006-01-02"), "items": items}, err
	})
}

var dhaka = func() *time.Location {
	l, err := time.LoadLocation("Asia/Dhaka")
	if err != nil {
		return time.FixedZone("BST", 6*3600)
	}
	return l
}()
