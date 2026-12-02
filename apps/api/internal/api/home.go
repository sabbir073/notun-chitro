package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/sabbir073/notun-chitro/apps/api/internal/auth"
	"github.com/sabbir073/notun-chitro/apps/api/internal/events"
	"github.com/sabbir073/notun-chitro/apps/api/internal/httpx"
)

// BlockTypes describes every homepage block the CMS can add. The public site
// has one renderer per type/layout.
var BlockTypes = []map[string]any{
	{"type": "lead", "label": "লিড এলাকা (প্রধান খবর + সর্বশেষ)", "layouts": []string{"lead_6"}, "slots": []string{"lead_1", "lead_2", "lead_3", "lead_4", "lead_5", "lead_6"}},
	{"type": "brief", "label": "এআই ডেইলি ব্রিফ"},
	{"type": "ad", "label": "বিজ্ঞাপন ব্যানার", "fields": []string{"slot"}},
	{"type": "district", "label": "আমার জেলা"},
	{"type": "section", "label": "একটি বিভাগ (বড় লেআউট)", "layouts": []string{"big_grid", "cards_4", "lead_list"}, "fields": []string{"section_id", "count"}},
	{"type": "section_columns", "label": "কয়েকটি বিভাগ পাশাপাশি", "layouts": []string{"lead_list", "lead_bullets", "thumb_list", "grid_2x2", "bullets", "lead_thumbs"}, "fields": []string{"columns"}},
	{"type": "widgets", "label": "উইজেট সারি (নামাজ, স্বর্ণ, মুদ্রা, আবহাওয়া, স্কোর)"},
	{"type": "photo_gallery", "label": "ফটো গ্যালারি", "fields": []string{"count"}},
	{"type": "video", "label": "ভিডিও গ্যালারি ও শর্টস", "fields": []string{"count"}},
	{"type": "opinion", "label": "মতামত", "fields": []string{"section_id", "count"}},
	{"type": "trio", "label": "ঘটনাপ্রবাহ · পডকাস্ট · অনলাইন ভোট", "fields": []string{"event_tag_id", "poll_id"}},
	{"type": "html", "label": "কাস্টম HTML", "fields": []string{"html"}},
}

type Block struct {
	ID       int            `json:"id"`
	Type     string         `json:"type"`
	Title    string         `json:"title"`
	Layout   string         `json:"layout"`
	Config   map[string]any `json:"config"`
	Sort     int            `json:"sort"`
	IsActive bool           `json:"is_active"`
}

type Column struct {
	Section  *SectionRef `json:"section"`
	Layout   string      `json:"layout"`
	Articles []Card      `json:"articles"`
}

type ResolvedBlock struct {
	Block
	Articles []Card    `json:"articles,omitempty"`
	Columns  []Column  `json:"columns,omitempty"`
	Section  *SectionRef `json:"section,omitempty"`
	Latest   []Card    `json:"latest,omitempty"`
	Popular  []Card    `json:"popular,omitempty"`
	Shorts   []Card    `json:"shorts,omitempty"`
	Extra    any       `json:"extra,omitempty"`
}

func (s *Server) loadBlocks(ctx context.Context, activeOnly bool) ([]Block, error) {
	q := `SELECT id, type, title, layout, config, sort, is_active FROM homepage_blocks`
	if activeOnly {
		q += ` WHERE is_active`
	}
	rows, err := s.DB.Query(ctx, q+` ORDER BY sort, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Block{}
	for rows.Next() {
		var b Block
		rows.Scan(&b.ID, &b.Type, &b.Title, &b.Layout, &b.Config, &b.Sort, &b.IsActive)
		if b.Config == nil {
			b.Config = map[string]any{}
		}
		out = append(out, b)
	}
	return out, nil
}

func cfgInt(c map[string]any, k string, def int) int {
	switch v := c[k].(type) {
	case float64:
		if v > 0 {
			return int(v)
		}
	case json.Number:
		n, _ := v.Int64()
		return int(n)
	}
	return def
}

func (s *Server) sectionRef(ctx context.Context, id int) *SectionRef {
	r := &SectionRef{}
	if s.DB.QueryRow(ctx, `SELECT id, slug, name FROM sections WHERE id=$1`, id).Scan(&r.ID, &r.Slug, &r.Name) != nil {
		return nil
	}
	return r
}

// fillCards returns count cards for a section, preferring stories not shown
// earlier on the page but topping up with repeats rather than leaving gaps.
func (s *Server) fillCards(ctx context.Context, sid, count int, used []int64) []Card {
	list, _ := s.latestCards(ctx, sid, count, 0, used)
	if len(list) >= count {
		return list
	}
	seen := map[int64]bool{}
	for _, c := range list {
		seen[c.ID] = true
	}
	more, _ := s.latestCards(ctx, sid, count, 0, nil)
	for _, c := range more {
		if len(list) >= count {
			break
		}
		if !seen[c.ID] {
			list = append(list, c)
		}
	}
	return list
}

// resolveHome builds the whole homepage, de-duplicating stories in order.
func (s *Server) resolveHome(ctx context.Context) (any, error) {
	blocks, err := s.loadBlocks(ctx, true)
	if err != nil {
		return nil, err
	}
	used := []int64{}
	markUsed := func(cs []Card) {
		for _, c := range cs {
			used = append(used, c.ID)
		}
	}
	out := []ResolvedBlock{}
	for _, b := range blocks {
		rb := ResolvedBlock{Block: b}
		switch b.Type {
		case "lead":
			n := cfgInt(b.Config, "count", 6)
			slots := map[string]int64{}
			rows, _ := s.DB.Query(ctx, `SELECT slot, article_id FROM homepage_slots WHERE article_id IS NOT NULL`)
			for rows.Next() {
				var k string
				var id int64
				rows.Scan(&k, &id)
				slots[k] = id
			}
			rows.Close()
			ids := []int64{}
			for i := 1; i <= n; i++ {
				if id, ok := slots["lead_"+itoa(i)]; ok {
					ids = append(ids, id)
				}
			}
			pinned, _ := s.cardsByIDs(ctx, ids)
			auto, _ := s.latestCards(ctx, 0, n, 0, ids)
			ai := 0
			for i := 1; i <= n; i++ {
				if id, ok := slots["lead_"+itoa(i)]; ok {
					if c, ok := pinned[id]; ok {
						rb.Articles = append(rb.Articles, c)
						continue
					}
				}
				if ai < len(auto) {
					rb.Articles = append(rb.Articles, auto[ai])
					ai++
				}
			}
			markUsed(rb.Articles)
			rb.Latest, _ = s.latestCards(ctx, 0, 8, 0, nil)
			rb.Popular, _ = s.popularCards(ctx, 48, 8)
		case "section":
			sid := cfgInt(b.Config, "section_id", 0)
			rb.Section = s.sectionRef(ctx, sid)
			rb.Articles = s.fillCards(ctx, sid, cfgInt(b.Config, "count", 5), used)
			markUsed(rb.Articles)
		case "section_columns":
			cols, _ := b.Config["columns"].([]any)
			for _, c := range cols {
				cm, _ := c.(map[string]any)
				sid := cfgInt(cm, "section_id", 0)
				layout, _ := cm["layout"].(string)
				count := cfgInt(cm, "count", 5)
				col := Column{Section: s.sectionRef(ctx, sid), Layout: layout}
				col.Articles = s.fillCards(ctx, sid, count, used)
				markUsed(col.Articles)
				rb.Columns = append(rb.Columns, col)
			}
		case "photo_gallery":
			rb.Articles, _ = s.cards(ctx, published+` AND a.type='photo' ORDER BY a.published_at DESC LIMIT $1`, cfgInt(b.Config, "count", 5))
		case "video":
			rb.Articles, _ = s.cards(ctx, published+` AND a.type='video' AND NOT coalesce((a.transparency->>'is_short')::bool,false) ORDER BY a.published_at DESC LIMIT $1`, cfgInt(b.Config, "count", 5))
			rb.Shorts, _ = s.cards(ctx, published+` AND a.type='video' AND coalesce((a.transparency->>'is_short')::bool,false) ORDER BY a.published_at DESC LIMIT 4`)
		case "opinion":
			sid := cfgInt(b.Config, "section_id", 0)
			if sid > 0 {
				rb.Section = s.sectionRef(ctx, sid)
				rb.Articles, _ = s.latestCards(ctx, sid, cfgInt(b.Config, "count", 4), 0, used)
			} else {
				rb.Articles, _ = s.cards(ctx, published+` AND a.type IN ('opinion','editorial') ORDER BY a.published_at DESC LIMIT $1`, cfgInt(b.Config, "count", 4))
			}
		case "trio":
			extra := map[string]any{}
			if tid := cfgInt(b.Config, "event_tag_id", 0); tid > 0 {
				var t TagRef
				if s.DB.QueryRow(ctx, `SELECT id, slug, name, kind FROM tags WHERE id=$1`, tid).Scan(&t.ID, &t.Slug, &t.Name, &t.Kind) == nil {
					extra["event"] = t
					rb.Articles, _ = s.cards(ctx, published+` AND EXISTS (SELECT 1 FROM article_tags x WHERE x.article_id=a.id AND x.tag_id=$1) ORDER BY a.published_at DESC LIMIT 4`, tid)
				}
			}
			rb.Latest, _ = s.cards(ctx, published+` AND a.type='podcast' ORDER BY a.published_at DESC LIMIT 4`)
			pid := cfgInt(b.Config, "poll_id", 0)
			if p, err := s.loadPoll(ctx, int64(pid)); err == nil {
				extra["poll"] = p
			}
			rb.Extra = extra
		case "brief":
			var data map[string]any
			if s.DB.QueryRow(ctx, `SELECT data FROM widget_data WHERE key='daily_brief'`).Scan(&data) == nil {
				rb.Extra = data
			}
		}
		out = append(out, rb)
	}
	return map[string]any{"blocks": out, "generated_at": time.Now()}, nil
}

func (s *Server) getHomepageAdmin(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	blocks, err := s.loadBlocks(ctx, false)
	if err != nil {
		return err
	}
	type slot struct {
		Slot      string    `json:"slot"`
		ArticleID *int64    `json:"article_id"`
		Headline  string    `json:"headline"`
		Pinned    bool      `json:"pinned"`
		UpdatedAt time.Time `json:"updated_at"`
	}
	slots := []slot{}
	rows, _ := s.DB.Query(ctx, `SELECT h.slot, h.article_id, coalesce(a.headline,''), h.pinned, h.updated_at FROM homepage_slots h LEFT JOIN articles a ON a.id=h.article_id ORDER BY h.slot`)
	for rows.Next() {
		var x slot
		rows.Scan(&x.Slot, &x.ArticleID, &x.Headline, &x.Pinned, &x.UpdatedAt)
		slots = append(slots, x)
	}
	rows.Close()
	preview, _ := s.resolveHome(ctx)
	httpx.OK(w, map[string]any{"blocks": blocks, "slots": slots, "block_types": BlockTypes, "preview": preview})
	return nil
}

func (s *Server) homeChanged(ctx context.Context) {
	s.Cache.Bump(ctx)
	events.EmitPool(ctx, s.DB, events.Event{Type: "homepage.changed", Tags: []string{"home"}, Paths: []string{"/"}})
}

func (s *Server) saveSlots(w http.ResponseWriter, r *http.Request) error {
	var in []struct {
		Slot      string `json:"slot"`
		ArticleID *int64 `json:"article_id"`
		Pinned    bool   `json:"pinned"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	u := auth.FromCtx(r.Context())
	for _, x := range in {
		if !strings.HasPrefix(x.Slot, "lead_") {
			continue
		}
		s.DB.Exec(r.Context(), `INSERT INTO homepage_slots(slot, article_id, pinned, updated_by, updated_at) VALUES($1,$2,$3,$4,now())
			ON CONFLICT (slot) DO UPDATE SET article_id=EXCLUDED.article_id, pinned=EXCLUDED.pinned, updated_by=EXCLUDED.updated_by, updated_at=now()`, x.Slot, x.ArticleID, x.Pinned, u.ID)
	}
	s.audit(r.Context(), r, "homepage.slots", "homepage", "", in)
	s.homeChanged(r.Context())
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

func (s *Server) saveBlocks(w http.ResponseWriter, r *http.Request) error {
	var in []Block
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	keep := []int{}
	for i, b := range in {
		if b.Config == nil {
			b.Config = map[string]any{}
		}
		if b.ID > 0 {
			tx.Exec(ctx, `UPDATE homepage_blocks SET type=$2, title=$3, layout=$4, config=$5, sort=$6, is_active=$7, updated_at=now() WHERE id=$1`, b.ID, b.Type, b.Title, b.Layout, jsonb(b.Config), i, b.IsActive)
			keep = append(keep, b.ID)
		} else {
			var id int
			tx.QueryRow(ctx, `INSERT INTO homepage_blocks(type,title,layout,config,sort,is_active) VALUES($1,$2,$3,$4,$5,$6) RETURNING id`, b.Type, b.Title, b.Layout, jsonb(b.Config), i, b.IsActive).Scan(&id)
			keep = append(keep, id)
		}
	}
	tx.Exec(ctx, `DELETE FROM homepage_blocks WHERE NOT (id = ANY($1))`, keep)
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.audit(ctx, r, "homepage.blocks", "homepage", "", nil)
	s.homeChanged(ctx)
	blocks, _ := s.loadBlocks(ctx, false)
	httpx.OK(w, blocks)
	return nil
}

// ───────── Breaking news ─────────

type Breaking struct {
	ID         int64      `json:"id"`
	Text       string     `json:"text"`
	URL        string     `json:"url"`
	ArticleID  *int64     `json:"article_id"`
	ShowTicker bool       `json:"show_ticker"`
	ShowBanner bool       `json:"show_banner"`
	SendPush   bool       `json:"send_push"`
	IsActive   bool       `json:"is_active"`
	ExpiresAt  *time.Time `json:"expires_at"`
	CreatedBy  string     `json:"created_by,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (s *Server) breakingList(ctx context.Context, activeOnly bool) ([]Breaking, error) {
	q := `SELECT b.id, b.text, b.url, b.article_id, b.show_ticker, b.show_banner, b.send_push, b.is_active, b.expires_at, coalesce(u.name,''), b.created_at
		FROM breaking_news b LEFT JOIN staff_users u ON u.id=b.created_by`
	if activeOnly {
		q += ` WHERE b.is_active AND (b.expires_at IS NULL OR b.expires_at > now())`
	}
	rows, err := s.DB.Query(ctx, q+` ORDER BY b.created_at DESC LIMIT 50`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Breaking{}
	for rows.Next() {
		var b Breaking
		rows.Scan(&b.ID, &b.Text, &b.URL, &b.ArticleID, &b.ShowTicker, &b.ShowBanner, &b.SendPush, &b.IsActive, &b.ExpiresAt, &b.CreatedBy, &b.CreatedAt)
		out = append(out, b)
	}
	return out, nil
}

func (s *Server) listBreaking(w http.ResponseWriter, r *http.Request) error {
	l, err := s.breakingList(r.Context(), false)
	if err != nil {
		return err
	}
	httpx.OK(w, l)
	return nil
}

func (s *Server) breakingChanged(ctx context.Context, push *events.PushMsg) {
	s.Cache.Bump(ctx)
	events.EmitPool(ctx, s.DB, events.Event{Type: "breaking.changed", Tags: []string{"layout", "home"}, Push: push})
}

func (s *Server) createBreaking(w http.ResponseWriter, r *http.Request) error {
	var in Breaking
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if strings.TrimSpace(in.Text) == "" {
		return httpx.Err(400, "ব্রেকিং লেখা দিন")
	}
	if in.SendPush && !auth.FromCtx(r.Context()).Can("article.publish.breaking") {
		return httpx.Err(403, "পুশ পাঠানোর অনুমতি নেই")
	}
	u := auth.FromCtx(r.Context())
	err := s.DB.QueryRow(r.Context(), `INSERT INTO breaking_news(text,url,article_id,show_ticker,show_banner,send_push,is_active,expires_at,created_by)
		VALUES($1,$2,$3,$4,$5,$6,true,$7,$8) RETURNING id`, strings.TrimSpace(in.Text), in.URL, in.ArticleID, in.ShowTicker, in.ShowBanner, in.SendPush, in.ExpiresAt, u.ID).Scan(&in.ID)
	if err != nil {
		return err
	}
	s.audit(r.Context(), r, "breaking.create", "breaking", in.ID, in)
	var pm *events.PushMsg
	if in.SendPush {
		pm = &events.PushMsg{Title: s.Settings.String(r.Context(), "site_name") + ": ব্রেকিং", Body: strings.TrimSpace(in.Text), URL: trimOr(in.URL, "/"), By: u.ID}
	}
	s.breakingChanged(r.Context(), pm)
	httpx.JSON(w, 201, in)
	return nil
}

func (s *Server) updateBreaking(w http.ResponseWriter, r *http.Request) error {
	var in Breaking
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	id := httpx.ParamInt(r, "id")
	_, err := s.DB.Exec(r.Context(), `UPDATE breaking_news SET text=$2, url=$3, article_id=$4, show_ticker=$5, show_banner=$6, is_active=$7, expires_at=$8 WHERE id=$1`,
		id, in.Text, in.URL, in.ArticleID, in.ShowTicker, in.ShowBanner, in.IsActive, in.ExpiresAt)
	if err != nil {
		return err
	}
	s.breakingChanged(r.Context(), nil)
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

func (s *Server) deleteBreaking(w http.ResponseWriter, r *http.Request) error {
	s.DB.Exec(r.Context(), `DELETE FROM breaking_news WHERE id=$1`, httpx.ParamInt(r, "id"))
	s.breakingChanged(r.Context(), nil)
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}
