package api

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/sabbir073/notun-chitro/apps/api/internal/bangla"
	"github.com/sabbir073/notun-chitro/apps/api/internal/events"
	"github.com/sabbir073/notun-chitro/apps/api/internal/httpx"
)

func (s *Server) structureChanged(ctx context.Context, typ string) {
	s.Cache.Bump(ctx)
	_ = events.EmitPool(ctx, s.DB, events.Event{Type: typ, Tags: []string{"layout", "home"}})
}

// ───────── Sections (categories) ─────────

type Section struct {
	ID          int    `json:"id"`
	ParentID    *int   `json:"parent_id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SEOTitle    string `json:"seo_title"`
	SEODesc     string `json:"seo_desc"`
	Color       string `json:"color"`
	Sort        int    `json:"sort"`
	IsActive    bool   `json:"is_active"`
	Articles    int    `json:"articles"`
}

func (s *Server) sections(ctx context.Context, activeOnly bool) ([]Section, error) {
	q := `SELECT s.id, s.parent_id, s.slug, s.name, s.description, s.seo_title, s.seo_desc, s.color, s.sort, s.is_active,
		(SELECT count(*) FROM articles a WHERE a.primary_section_id=s.id AND a.status='published') FROM sections s`
	if activeOnly {
		q += ` WHERE s.is_active`
	}
	rows, err := s.DB.Query(ctx, q+` ORDER BY s.sort, s.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Section{}
	for rows.Next() {
		var x Section
		if err := rows.Scan(&x.ID, &x.ParentID, &x.Slug, &x.Name, &x.Description, &x.SEOTitle, &x.SEODesc, &x.Color, &x.Sort, &x.IsActive, &x.Articles); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, nil
}

func (s *Server) listSections(w http.ResponseWriter, r *http.Request) error {
	list, err := s.sections(r.Context(), false)
	if err != nil {
		return err
	}
	httpx.OK(w, list)
	return nil
}

func (s *Server) saveSection(w http.ResponseWriter, r *http.Request) error {
	var in Section
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return httpx.Err(400, "বিভাগের নাম দিন")
	}
	in.Slug = bangla.Slugify(trimOr(in.Slug, in.Name))
	if reservedSlugs[in.Slug] {
		return httpx.Err(400, "এই স্লাগটি সাইটের নিজস্ব পাতার জন্য সংরক্ষিত, অন্য স্লাগ দিন")
	}
	id := httpx.ParamInt(r, "id")
	if id > 0 && in.ParentID != nil && int64(*in.ParentID) == id {
		return httpx.Err(400, "বিভাগ নিজের উপ-বিভাগ হতে পারে না")
	}
	var err error
	if id == 0 {
		err = s.DB.QueryRow(r.Context(), `INSERT INTO sections(parent_id,slug,name,description,seo_title,seo_desc,color,sort,is_active)
			VALUES($1,$2,$3,$4,$5,$6,$7,(SELECT coalesce(max(sort),0)+1 FROM sections),$8) RETURNING id`,
			in.ParentID, in.Slug, in.Name, in.Description, in.SEOTitle, in.SEODesc, in.Color, in.IsActive).Scan(&in.ID)
	} else {
		in.ID = int(id)
		_, err = s.DB.Exec(r.Context(), `UPDATE sections SET parent_id=$2, slug=$3, name=$4, description=$5, seo_title=$6, seo_desc=$7, color=$8, is_active=$9 WHERE id=$1`,
			id, in.ParentID, in.Slug, in.Name, in.Description, in.SEOTitle, in.SEODesc, in.Color, in.IsActive)
	}
	if err != nil {
		if strings.Contains(err.Error(), "unique") {
			return httpx.Err(409, "এই স্লাগে আরেকটি বিভাগ আছে")
		}
		return err
	}
	s.audit(r.Context(), r, "section.save", "section", in.ID, in)
	s.structureChanged(r.Context(), "section.changed")
	httpx.OK(w, in)
	return nil
}

func (s *Server) deleteSection(w http.ResponseWriter, r *http.Request) error {
	id := httpx.ParamInt(r, "id")
	var n int
	s.DB.QueryRow(r.Context(), `SELECT count(*) FROM articles WHERE primary_section_id=$1 AND status<>'trashed'`, id).Scan(&n)
	if n > 0 {
		return httpx.Err(409, "এই বিভাগে খবর আছে। আগে খবরগুলো অন্য বিভাগে সরান অথবা বিভাগটি নিষ্ক্রিয় করুন।")
	}
	if _, err := s.DB.Exec(r.Context(), `DELETE FROM sections WHERE id=$1`, id); err != nil {
		return err
	}
	s.audit(r.Context(), r, "section.delete", "section", id, nil)
	s.structureChanged(r.Context(), "section.changed")
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

func (s *Server) reorderSections(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		IDs []int `json:"ids"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	for i, id := range in.IDs {
		s.DB.Exec(r.Context(), `UPDATE sections SET sort=$2 WHERE id=$1`, id, i+1)
	}
	s.structureChanged(r.Context(), "section.changed")
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

// ───────── Menus & mega menu ─────────

type MenuItem struct {
	ID        int        `json:"id"`
	ParentID  *int       `json:"parent_id,omitempty"`
	Label     string     `json:"label"`
	URL       string     `json:"url"`
	SectionID *int       `json:"section_id"`
	Icon      string     `json:"icon"`
	Highlight bool       `json:"highlight"`
	NewTab    bool       `json:"new_tab"`
	IsActive  bool       `json:"is_active"`
	Children  []MenuItem `json:"children"`
}

type Menu struct {
	ID    int        `json:"id"`
	Key   string     `json:"key"`
	Name  string     `json:"name"`
	Items []MenuItem `json:"items"`
}

func (s *Server) loadMenu(ctx context.Context, key string, activeOnly bool) (*Menu, error) {
	m := &Menu{}
	if err := s.DB.QueryRow(ctx, `SELECT id, key, name FROM menus WHERE key=$1`, key).Scan(&m.ID, &m.Key, &m.Name); err != nil {
		return nil, err
	}
	q := `SELECT i.id, i.parent_id, i.label, i.url, i.section_id, i.icon, i.highlight, i.new_tab, i.is_active, coalesce(s.slug,''), coalesce(s.name,'')
		FROM menu_items i LEFT JOIN sections s ON s.id=i.section_id WHERE i.menu_id=$1`
	if activeOnly {
		q += ` AND i.is_active`
	}
	rows, err := s.DB.Query(ctx, q+` ORDER BY i.sort, i.id`, m.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	all := []MenuItem{}
	for rows.Next() {
		var it MenuItem
		var secSlug, secName string
		rows.Scan(&it.ID, &it.ParentID, &it.Label, &it.URL, &it.SectionID, &it.Icon, &it.Highlight, &it.NewTab, &it.IsActive, &secSlug, &secName)
		if it.Label == "" {
			it.Label = secName
		}
		if it.URL == "" && secSlug != "" {
			it.URL = "/" + secSlug
		}
		it.Children = []MenuItem{}
		all = append(all, it)
	}
	m.Items = []MenuItem{}
	for _, it := range all {
		if it.ParentID == nil {
			for _, c := range all {
				if c.ParentID != nil && *c.ParentID == it.ID {
					it.Children = append(it.Children, c)
				}
			}
			m.Items = append(m.Items, it)
		}
	}
	return m, nil
}

func (s *Server) listMenus(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.DB.Query(r.Context(), `SELECT m.id, m.key, m.name, (SELECT count(*) FROM menu_items i WHERE i.menu_id=m.id) FROM menus m ORDER BY m.id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, n int
		var key, name string
		rows.Scan(&id, &key, &name, &n)
		out = append(out, map[string]any{"id": id, "key": key, "name": name, "count": n})
	}
	httpx.OK(w, out)
	return nil
}

func (s *Server) getMenu(w http.ResponseWriter, r *http.Request) error {
	m, err := s.loadMenu(r.Context(), chi.URLParam(r, "key"), false)
	if err != nil {
		return err
	}
	httpx.OK(w, m)
	return nil
}

// saveMenu replaces the whole item tree of one menu.
func (s *Server) saveMenu(w http.ResponseWriter, r *http.Request) error {
	key := chi.URLParam(r, "key")
	var in Menu
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var menuID int
	name := trimOr(in.Name, key)
	if err := tx.QueryRow(ctx, `INSERT INTO menus(key,name) VALUES($1,$2) ON CONFLICT (key) DO UPDATE SET name=EXCLUDED.name RETURNING id`, key, name).Scan(&menuID); err != nil {
		return err
	}
	tx.Exec(ctx, `DELETE FROM menu_items WHERE menu_id=$1`, menuID)
	var insert func(items []MenuItem, parent *int) error
	insert = func(items []MenuItem, parent *int) error {
		for i, it := range items {
			if strings.TrimSpace(it.Label) == "" && it.SectionID == nil {
				return httpx.Err(400, "মেনু আইটেমের নাম দিন")
			}
			url := strings.TrimSpace(it.URL)
			if it.SectionID != nil {
				url = "" // derived from section slug at read time, stays correct if slug changes
			}
			var id int
			if err := tx.QueryRow(ctx, `INSERT INTO menu_items(menu_id,parent_id,label,url,section_id,icon,highlight,new_tab,sort,is_active)
				VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`, menuID, parent, it.Label, url, it.SectionID, it.Icon, it.Highlight, it.NewTab, i, it.IsActive).Scan(&id); err != nil {
				return err
			}
			if len(it.Children) > 0 {
				if err := insert(it.Children, &id); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := insert(in.Items, nil); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.audit(ctx, r, "menu.save", "menu", key, nil)
	s.structureChanged(ctx, "menu.changed")
	m, _ := s.loadMenu(ctx, key, false)
	httpx.OK(w, m)
	return nil
}

// ───────── Tags, topics, events ─────────

type Tag struct {
	ID           int    `json:"id"`
	Slug         string `json:"slug"`
	Name         string `json:"name"`
	Kind         string `json:"kind"`
	Intro        string `json:"intro"`
	CoverMediaID *int64 `json:"cover_media_id"`
	IsTrending   bool   `json:"is_trending"`
	TrendingSort int    `json:"trending_sort"`
	Articles     int    `json:"articles"`
}

func (s *Server) listTags(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	args := []any{}
	where := "true"
	if k := q.Get("kind"); k != "" {
		args = append(args, k)
		where += " AND t.kind=$1"
	}
	if text := strings.TrimSpace(q.Get("q")); text != "" {
		args = append(args, text)
		where += " AND t.name ILIKE '%' || $" + itoa(len(args)) + " || '%'"
	}
	if q.Get("trending") == "1" {
		where += " AND t.is_trending"
	}
	rows, err := s.DB.Query(r.Context(), `SELECT t.id, t.slug, t.name, t.kind, t.intro, t.cover_media_id, t.is_trending, t.trending_sort,
		(SELECT count(*) FROM article_tags at WHERE at.tag_id=t.id) FROM tags t WHERE `+where+` ORDER BY t.is_trending DESC, t.trending_sort, t.created_at DESC LIMIT 200`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []Tag{}
	for rows.Next() {
		var t Tag
		rows.Scan(&t.ID, &t.Slug, &t.Name, &t.Kind, &t.Intro, &t.CoverMediaID, &t.IsTrending, &t.TrendingSort, &t.Articles)
		out = append(out, t)
	}
	httpx.OK(w, out)
	return nil
}

func (s *Server) saveTag(w http.ResponseWriter, r *http.Request) error {
	var in Tag
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return httpx.Err(400, "নাম দিন")
	}
	if in.Kind == "" {
		in.Kind = "tag"
	}
	in.Slug = bangla.Slugify(trimOr(in.Slug, in.Name))
	id := httpx.ParamInt(r, "id")
	var err error
	if id == 0 {
		// Return the existing tag when the same name is added again from the editor.
		err = s.DB.QueryRow(r.Context(), `INSERT INTO tags(slug,name,kind,intro,cover_media_id,is_trending,trending_sort) VALUES($1,$2,$3,$4,$5,$6,$7)
			ON CONFLICT (slug) DO UPDATE SET slug=EXCLUDED.slug RETURNING id, slug, name, kind`,
			in.Slug, in.Name, in.Kind, in.Intro, in.CoverMediaID, in.IsTrending, in.TrendingSort).Scan(&in.ID, &in.Slug, &in.Name, &in.Kind)
	} else {
		in.ID = int(id)
		_, err = s.DB.Exec(r.Context(), `UPDATE tags SET slug=$2, name=$3, kind=$4, intro=$5, cover_media_id=$6, is_trending=$7, trending_sort=$8 WHERE id=$1`,
			id, in.Slug, in.Name, in.Kind, in.Intro, in.CoverMediaID, in.IsTrending, in.TrendingSort)
	}
	if err != nil {
		return err
	}
	s.structureChanged(r.Context(), "tag.changed")
	httpx.OK(w, in)
	return nil
}

func (s *Server) deleteTag(w http.ResponseWriter, r *http.Request) error {
	s.DB.Exec(r.Context(), `DELETE FROM tags WHERE id=$1`, httpx.ParamInt(r, "id"))
	s.structureChanged(r.Context(), "tag.changed")
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

// ───────── Static pages ─────────

type Page struct {
	ID        int       `json:"id"`
	Slug      string    `json:"slug"`
	Title     string    `json:"title"`
	BodyHTML  string    `json:"body_html"`
	SEODesc   string    `json:"seo_desc"`
	IsActive  bool      `json:"is_active"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (s *Server) listPages(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.DB.Query(r.Context(), `SELECT id, slug, title, body_html, seo_desc, is_active, updated_at FROM pages ORDER BY id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []Page{}
	for rows.Next() {
		var p Page
		rows.Scan(&p.ID, &p.Slug, &p.Title, &p.BodyHTML, &p.SEODesc, &p.IsActive, &p.UpdatedAt)
		out = append(out, p)
	}
	httpx.OK(w, out)
	return nil
}

func (s *Server) savePage(w http.ResponseWriter, r *http.Request) error {
	var in Page
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if strings.TrimSpace(in.Title) == "" {
		return httpx.Err(400, "শিরোনাম দিন")
	}
	in.Slug = bangla.Slugify(trimOr(in.Slug, in.Title))
	in.BodyHTML = sanitizer.Sanitize(in.BodyHTML)
	id := httpx.ParamInt(r, "id")
	var err error
	if id == 0 {
		err = s.DB.QueryRow(r.Context(), `INSERT INTO pages(slug,title,body_html,seo_desc,is_active) VALUES($1,$2,$3,$4,$5) RETURNING id`, in.Slug, in.Title, in.BodyHTML, in.SEODesc, in.IsActive).Scan(&in.ID)
	} else {
		in.ID = int(id)
		_, err = s.DB.Exec(r.Context(), `UPDATE pages SET slug=$2, title=$3, body_html=$4, seo_desc=$5, is_active=$6, updated_at=now() WHERE id=$1`, id, in.Slug, in.Title, in.BodyHTML, in.SEODesc, in.IsActive)
	}
	if err != nil {
		return err
	}
	s.Cache.Bump(r.Context())
	events.EmitPool(r.Context(), s.DB, events.Event{Type: "page.changed", Paths: []string{"/page/" + in.Slug}})
	httpx.OK(w, in)
	return nil
}

func (s *Server) deletePage(w http.ResponseWriter, r *http.Request) error {
	var slug string
	s.DB.QueryRow(r.Context(), `DELETE FROM pages WHERE id=$1 RETURNING slug`, httpx.ParamInt(r, "id")).Scan(&slug)
	s.Cache.Bump(r.Context())
	events.EmitPool(r.Context(), s.DB, events.Event{Type: "page.changed", Paths: []string{"/page/" + slug}})
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

// ───────── Locations ─────────

type LocTree struct {
	Divisions []struct {
		ID     int    `json:"id"`
		Name   string `json:"name"`
		NameBn string `json:"name_bn"`
		Slug   string `json:"slug"`
	} `json:"divisions"`
	Districts []struct {
		ID         int    `json:"id"`
		DivisionID int    `json:"division_id"`
		Name       string `json:"name"`
		NameBn     string `json:"name_bn"`
		Slug       string `json:"slug"`
	} `json:"districts"`
	Upazilas []struct {
		ID         int    `json:"id"`
		DistrictID int    `json:"district_id"`
		NameBn     string `json:"name_bn"`
		Slug       string `json:"slug"`
	} `json:"upazilas"`
}

func (s *Server) locTree(ctx context.Context) (*LocTree, error) {
	t := &LocTree{}
	rows, err := s.DB.Query(ctx, `SELECT id, name, name_bn, slug FROM divisions ORDER BY name_bn`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var d struct {
			ID     int    `json:"id"`
			Name   string `json:"name"`
			NameBn string `json:"name_bn"`
			Slug   string `json:"slug"`
		}
		rows.Scan(&d.ID, &d.Name, &d.NameBn, &d.Slug)
		t.Divisions = append(t.Divisions, d)
	}
	rows.Close()
	rows, _ = s.DB.Query(ctx, `SELECT id, division_id, name, name_bn, slug FROM districts ORDER BY name_bn`)
	for rows.Next() {
		var d struct {
			ID         int    `json:"id"`
			DivisionID int    `json:"division_id"`
			Name       string `json:"name"`
			NameBn     string `json:"name_bn"`
			Slug       string `json:"slug"`
		}
		rows.Scan(&d.ID, &d.DivisionID, &d.Name, &d.NameBn, &d.Slug)
		t.Districts = append(t.Districts, d)
	}
	rows.Close()
	rows, _ = s.DB.Query(ctx, `SELECT id, district_id, name_bn, slug FROM upazilas ORDER BY name_bn`)
	for rows.Next() {
		var d struct {
			ID         int    `json:"id"`
			DistrictID int    `json:"district_id"`
			NameBn     string `json:"name_bn"`
			Slug       string `json:"slug"`
		}
		rows.Scan(&d.ID, &d.DistrictID, &d.NameBn, &d.Slug)
		t.Upazilas = append(t.Upazilas, d)
	}
	rows.Close()
	return t, nil
}

func (s *Server) adminLocations(w http.ResponseWriter, r *http.Request) error {
	t, err := s.locTree(r.Context())
	if err != nil {
		return err
	}
	httpx.OK(w, t)
	return nil
}

func itoa(n int) string { return strconv.Itoa(n) }

// reservedSlugs are top-level paths of the public site that a section may not take.
var reservedSlugs = func() map[string]bool {
	m := map[string]bool{}
	for _, s := range strings.Fields("media img api _next latest popular live live-tv shorts topic district division my-district search page archive converter prayer-times brief login account saved for-you offline sitemap sitemap.xml news-sitemap.xml rss.xml robots.txt ads.txt manifest.webmanifest sw.js favicon.ico icons author photocard") {
		m[s] = true
	}
	return m
}()
