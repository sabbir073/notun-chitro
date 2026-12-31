package api

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/microcosm-cc/bluemonday"

	"github.com/sabbir073/notun-chitro/apps/api/internal/auth"
	"github.com/sabbir073/notun-chitro/apps/api/internal/bangla"
	"github.com/sabbir073/notun-chitro/apps/api/internal/events"
	"github.com/sabbir073/notun-chitro/apps/api/internal/httpx"
)

// ArticleInput is what the CMS editor sends on save.
type ArticleInput struct {
	Type             string         `json:"type"`
	Kicker           string         `json:"kicker"`
	Headline         string         `json:"headline"`
	Subheadline      string         `json:"subheadline"`
	Summary          string         `json:"summary"`
	Slug             string         `json:"slug"`
	Body             map[string]any `json:"body"`
	BodyHTML         string         `json:"body_html"`
	SEOTitle         string         `json:"seo_title"`
	SEODesc          string         `json:"seo_desc"`
	SocialTitle      string         `json:"social_title"`
	Byline           string         `json:"byline"`
	Dateline         string         `json:"dateline"`
	PrimarySectionID *int           `json:"primary_section_id"`
	SectionIDs       []int          `json:"section_ids"`
	TagIDs           []int          `json:"tag_ids"`
	Locations        []Location     `json:"locations"`
	FeaturedMediaID  *int64         `json:"featured_media_id"`
	GalleryMediaIDs  []int64        `json:"gallery_media_ids"`
	VideoURL         string         `json:"video_url"`
	AudioMediaID     *int64         `json:"audio_media_id"`
	IsBreaking       bool           `json:"is_breaking"`
	IsSponsored      bool           `json:"is_sponsored"`
	CommentsEnabled  bool           `json:"comments_enabled"`
	SendPush         bool           `json:"send_push"`
	ReportType       string         `json:"report_type"`
	Transparency     map[string]any `json:"transparency"`
	RevisionNote     string         `json:"revision_note"`
}

type Location struct {
	DivisionID *int `json:"division_id"`
	DistrictID *int `json:"district_id"`
	UpazilaID  *int `json:"upazila_id"`
}

var sanitizer = func() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowAttrs("class").Globally()
	p.AllowDataAttributes()
	p.AllowElements("figure", "figcaption", "aside", "mark", "u", "s")
	p.AllowAttrs("src", "alt", "width", "height", "loading").OnElements("img")
	p.AllowAttrs("style").Matching(regexp.MustCompile(`^text-align:\s*(left|right|center|justify);?$`)).OnElements("p", "h2", "h3", "h4")
	p.AllowAttrs("target", "rel").OnElements("a")
	// Embedded video: YouTube only.
	p.AllowElements("iframe")
	p.AllowAttrs("src").Matching(regexp.MustCompile(`^https://www\.youtube(-nocookie)?\.com/embed/[\w-]+(\?[\w=&;%-]*)?$`)).OnElements("iframe")
	p.AllowAttrs("width", "height", "allowfullscreen", "frameborder", "allow", "loading").OnElements("iframe")
	return p
}()

var tagRe = regexp.MustCompile(`<[^>]+>`)
var spaceRe = regexp.MustCompile(`\s+`)

func htmlToText(h string) string {
	t := tagRe.ReplaceAllString(strings.ReplaceAll(h, "</p>", "</p> "), " ")
	return strings.TrimSpace(spaceRe.ReplaceAllString(html.UnescapeString(t), " "))
}

// SanitizeHTML and HTMLToText give the importer the same rules as the editor.
func SanitizeHTML(h string) string { return sanitizer.Sanitize(h) }
func HTMLToText(h string) string   { return htmlToText(h) }

var validTypes = map[string]bool{"news": true, "opinion": true, "editorial": true, "live": true, "video": true, "photo": true, "podcast": true}

func (s *Server) listArticles(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	u := auth.FromCtx(r.Context())
	page := httpx.QueryInt(r, "page", 1)
	per := 30
	where := []string{"a.status <> 'trashed'"}
	args := []any{}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if st := q.Get("status"); st != "" {
		if st == "trashed" {
			where[0] = "a.status = 'trashed'"
		} else {
			add("a.status = $%d", st)
		}
	}
	if t := q.Get("type"); t != "" {
		add("a.type = $%d", t)
	}
	if sec := q.Get("section"); sec != "" {
		add("a.primary_section_id = $%d::int", sec)
	}
	if text := strings.TrimSpace(q.Get("q")); text != "" {
		add("a.headline ILIKE '%%' || $%d || '%%'", text)
	}
	if q.Get("mine") == "1" || !u.Can("article.edit.any") {
		add("a.author_id = $%d", u.ID)
	}
	args = append(args, per, (page-1)*per)
	sql := `SELECT a.id, a.headline, a.status, a.type, a.is_breaking, a.updated_at, a.published_at, a.scheduled_at, a.view_count,
		coalesce(s.name,''), coalesce(au.name,''), coalesce(lk.name,''), a.locked_at, m.object_key,
		count(*) OVER()
		FROM articles a LEFT JOIN sections s ON s.id=a.primary_section_id
		LEFT JOIN staff_users au ON au.id=a.author_id
		LEFT JOIN staff_users lk ON lk.id=a.locked_by
		LEFT JOIN media m ON m.id=a.featured_media_id
		WHERE ` + strings.Join(where, " AND ") + fmt.Sprintf(` ORDER BY coalesce(a.published_at, a.updated_at) DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	rows, err := s.DB.Query(r.Context(), sql, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	type item struct {
		ID          int64      `json:"id"`
		Headline    string     `json:"headline"`
		Status      string     `json:"status"`
		Type        string     `json:"type"`
		IsBreaking  bool       `json:"is_breaking"`
		UpdatedAt   time.Time  `json:"updated_at"`
		PublishedAt *time.Time `json:"published_at"`
		ScheduledAt *time.Time `json:"scheduled_at"`
		Views       int64      `json:"views"`
		Section     string     `json:"section"`
		Author      string     `json:"author"`
		LockedBy    string     `json:"locked_by,omitempty"`
		LockedAt    *time.Time `json:"locked_at,omitempty"`
		Image       *string    `json:"image"`
	}
	list := []item{}
	total := 0
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.ID, &it.Headline, &it.Status, &it.Type, &it.IsBreaking, &it.UpdatedAt, &it.PublishedAt, &it.ScheduledAt, &it.Views,
			&it.Section, &it.Author, &it.LockedBy, &it.LockedAt, &it.Image, &total); err != nil {
			return err
		}
		list = append(list, it)
	}
	counts := map[string]int{}
	crow, _ := s.DB.Query(r.Context(), `SELECT status, count(*) FROM articles GROUP BY status`)
	for crow.Next() {
		var st string
		var n int
		crow.Scan(&st, &n)
		counts[st] = n
	}
	crow.Close()
	httpx.OK(w, map[string]any{"items": list, "total": total, "page": page, "per_page": per, "counts": counts})
	return nil
}

func (s *Server) createArticle(w http.ResponseWriter, r *http.Request) error {
	u := auth.FromCtx(r.Context())
	var in ArticleInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if strings.TrimSpace(in.Headline) == "" {
		in.Headline = "শিরোনামহীন খসড়া"
	}
	if !validTypes[in.Type] {
		in.Type = "news"
	}
	var id int64
	err := s.DB.QueryRow(r.Context(), `INSERT INTO articles(slug, type, headline, author_id, last_editor_id, primary_section_id, byline, comments_enabled)
		VALUES($1,$2,$3,$4,$4,$5,$6,true) RETURNING id`, bangla.Slugify(in.Headline), in.Type, in.Headline, u.ID, in.PrimarySectionID, in.Byline).Scan(&id)
	if err != nil {
		return err
	}
	s.audit(r.Context(), r, "article.create", "article", id, nil)
	httpx.JSON(w, 201, map[string]any{"id": id})
	return nil
}

type ArticleFull struct {
	ID               int64          `json:"id"`
	Slug             string         `json:"slug"`
	Type             string         `json:"type"`
	Status           string         `json:"status"`
	Kicker           string         `json:"kicker"`
	Headline         string         `json:"headline"`
	Subheadline      string         `json:"subheadline"`
	Summary          string         `json:"summary"`
	Body             map[string]any `json:"body"`
	BodyHTML         string         `json:"body_html"`
	SEOTitle         string         `json:"seo_title"`
	SEODesc          string         `json:"seo_desc"`
	SocialTitle      string         `json:"social_title"`
	Byline           string         `json:"byline"`
	Dateline         string         `json:"dateline"`
	PrimarySectionID *int           `json:"primary_section_id"`
	FeaturedMediaID  *int64         `json:"featured_media_id"`
	VideoURL         string         `json:"video_url"`
	AudioMediaID     *int64         `json:"audio_media_id"`
	AudioKey         string         `json:"audio_key"`
	AudioTitle       string         `json:"audio_title"`
	IsBreaking       bool           `json:"is_breaking"`
	IsSponsored      bool           `json:"is_sponsored"`
	CommentsEnabled  bool           `json:"comments_enabled"`
	SendPush         bool           `json:"send_push"`
	ReportType       string         `json:"report_type"`
	Transparency     map[string]any `json:"transparency"`
	ReadingMinutes   int            `json:"reading_minutes"`
	WordCount        int            `json:"word_count"`
	ViewCount        int64          `json:"view_count"`
	AuthorID         *int64         `json:"author_id"`
	AuthorName       string         `json:"author_name"`
	LockedBy         *int64         `json:"locked_by"`
	LockedByName     string         `json:"locked_by_name"`
	LockedAt         *time.Time     `json:"locked_at"`
	ScheduledAt      *time.Time     `json:"scheduled_at"`
	PublishedAt      *time.Time     `json:"published_at"`
	FirstPublishedAt *time.Time     `json:"first_published_at"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	SectionIDs       []int          `json:"section_ids"`
	TagIDs           []int          `json:"tag_ids"`
	Tags             []TagRef       `json:"tags"`
	Locations        []LocationRef  `json:"locations"`
	GalleryMediaIDs  []int64        `json:"gallery_media_ids"`
	FeaturedImage    *Image         `json:"featured_image"`
	Gallery          []Image        `json:"gallery"`
	Section          *SectionRef    `json:"section"`
}

type TagRef struct {
	ID   int    `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type LocationRef struct {
	DivisionID   *int   `json:"division_id"`
	DistrictID   *int   `json:"district_id"`
	UpazilaID    *int   `json:"upazila_id"`
	DivisionName string `json:"division_name,omitempty"`
	DistrictName string `json:"district_name,omitempty"`
	DistrictSlug string `json:"district_slug,omitempty"`
	UpazilaName  string `json:"upazila_name,omitempty"`
}

func (s *Server) loadArticle(ctx context.Context, id int64) (*ArticleFull, error) {
	a := &ArticleFull{}
	err := s.DB.QueryRow(ctx, `SELECT a.id, a.slug, a.type, a.status, a.kicker, a.headline, a.subheadline, a.summary, a.body, a.body_html,
		a.seo_title, a.seo_desc, a.social_title, a.byline, a.dateline, a.primary_section_id, a.featured_media_id, a.video_url, a.audio_media_id,
		a.is_breaking, a.is_sponsored, a.comments_enabled, a.send_push, a.report_type, a.transparency, a.reading_minutes, a.word_count, a.view_count,
		a.author_id, coalesce(au.name,''), a.locked_by, coalesce(lk.name,''), a.locked_at, a.scheduled_at, a.published_at, a.first_published_at, a.created_at, a.updated_at
		FROM articles a LEFT JOIN staff_users au ON au.id=a.author_id LEFT JOIN staff_users lk ON lk.id=a.locked_by WHERE a.id=$1`, id).Scan(
		&a.ID, &a.Slug, &a.Type, &a.Status, &a.Kicker, &a.Headline, &a.Subheadline, &a.Summary, &a.Body, &a.BodyHTML,
		&a.SEOTitle, &a.SEODesc, &a.SocialTitle, &a.Byline, &a.Dateline, &a.PrimarySectionID, &a.FeaturedMediaID, &a.VideoURL, &a.AudioMediaID,
		&a.IsBreaking, &a.IsSponsored, &a.CommentsEnabled, &a.SendPush, &a.ReportType, &a.Transparency, &a.ReadingMinutes, &a.WordCount, &a.ViewCount,
		&a.AuthorID, &a.AuthorName, &a.LockedBy, &a.LockedByName, &a.LockedAt, &a.ScheduledAt, &a.PublishedAt, &a.FirstPublishedAt, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if a.AudioMediaID != nil {
		s.DB.QueryRow(ctx, `SELECT object_key, title FROM media WHERE id=$1`, *a.AudioMediaID).Scan(&a.AudioKey, &a.AudioTitle)
	}
	a.SectionIDs = []int{}
	rows, _ := s.DB.Query(ctx, `SELECT section_id FROM article_sections WHERE article_id=$1`, id)
	for rows.Next() {
		var x int
		rows.Scan(&x)
		a.SectionIDs = append(a.SectionIDs, x)
	}
	rows.Close()
	a.Tags, a.TagIDs = []TagRef{}, []int{}
	rows, _ = s.DB.Query(ctx, `SELECT t.id, t.slug, t.name, t.kind FROM article_tags at JOIN tags t ON t.id=at.tag_id WHERE at.article_id=$1 ORDER BY t.kind DESC, t.name`, id)
	for rows.Next() {
		var t TagRef
		rows.Scan(&t.ID, &t.Slug, &t.Name, &t.Kind)
		a.Tags = append(a.Tags, t)
		a.TagIDs = append(a.TagIDs, t.ID)
	}
	rows.Close()
	a.Locations = []LocationRef{}
	rows, _ = s.DB.Query(ctx, `SELECT l.division_id, l.district_id, l.upazila_id, coalesce(dv.name_bn,''), coalesce(d.name_bn,''), coalesce(d.slug,''), coalesce(u.name_bn,'')
		FROM article_locations l LEFT JOIN divisions dv ON dv.id=l.division_id LEFT JOIN districts d ON d.id=l.district_id LEFT JOIN upazilas u ON u.id=l.upazila_id WHERE l.article_id=$1`, id)
	for rows.Next() {
		var l LocationRef
		rows.Scan(&l.DivisionID, &l.DistrictID, &l.UpazilaID, &l.DivisionName, &l.DistrictName, &l.DistrictSlug, &l.UpazilaName)
		a.Locations = append(a.Locations, l)
	}
	rows.Close()
	a.Gallery, a.GalleryMediaIDs = []Image{}, []int64{}
	rows, _ = s.DB.Query(ctx, `SELECT m.id, m.object_key, m.width, m.height, m.focal_x, m.focal_y, coalesce(nullif(am.caption,''), m.caption), m.credit, m.alt
		FROM article_media am JOIN media m ON m.id=am.media_id WHERE am.article_id=$1 ORDER BY am.sort`, id)
	for rows.Next() {
		var im Image
		rows.Scan(&im.ID, &im.Key, &im.Width, &im.Height, &im.FocalX, &im.FocalY, &im.Caption, &im.Credit, &im.Alt)
		a.Gallery = append(a.Gallery, im)
		a.GalleryMediaIDs = append(a.GalleryMediaIDs, im.ID)
	}
	rows.Close()
	if a.FeaturedMediaID != nil {
		im := Image{}
		if s.DB.QueryRow(ctx, `SELECT id, object_key, width, height, focal_x, focal_y, caption, credit, alt FROM media WHERE id=$1`, *a.FeaturedMediaID).
			Scan(&im.ID, &im.Key, &im.Width, &im.Height, &im.FocalX, &im.FocalY, &im.Caption, &im.Credit, &im.Alt) == nil {
			a.FeaturedImage = &im
		}
	}
	if a.PrimarySectionID != nil {
		sr := SectionRef{}
		if s.DB.QueryRow(ctx, `SELECT id, slug, name FROM sections WHERE id=$1`, *a.PrimarySectionID).Scan(&sr.ID, &sr.Slug, &sr.Name) == nil {
			a.Section = &sr
		}
	}
	return a, nil
}

func (s *Server) canEdit(u *auth.User, a *ArticleFull) bool {
	if u.Can("article.edit.any") {
		return true
	}
	return u.Can("article.edit.own") && a.AuthorID != nil && *a.AuthorID == u.ID && a.Status != "published"
}

func (s *Server) getArticle(w http.ResponseWriter, r *http.Request) error {
	a, err := s.loadArticle(r.Context(), httpx.ParamInt(r, "id"))
	if err != nil {
		return err
	}
	u := auth.FromCtx(r.Context())
	if !s.canEdit(u, a) && !(a.AuthorID != nil && *a.AuthorID == u.ID) {
		return httpx.ErrForbidden
	}
	var corrections []map[string]any
	rows, _ := s.DB.Query(r.Context(), `SELECT id, note, created_at FROM corrections WHERE article_id=$1 ORDER BY created_at DESC`, a.ID)
	for rows.Next() {
		var id int64
		var note string
		var at time.Time
		rows.Scan(&id, &note, &at)
		corrections = append(corrections, map[string]any{"id": id, "note": note, "created_at": at})
	}
	rows.Close()
	httpx.OK(w, map[string]any{"article": a, "corrections": corrections, "can_edit": s.canEdit(u, a), "can_publish": u.Can("article.publish")})
	return nil
}

func (s *Server) lockMinutes(ctx context.Context) int {
	return max0(s.Settings.Int(ctx, "edit_lock_minutes"), 10)
}

// checkLock returns an error when another user holds a fresh edit lock.
func (s *Server) checkLock(ctx context.Context, a *ArticleFull, u *auth.User) error {
	if a.LockedBy != nil && *a.LockedBy != u.ID && a.LockedAt != nil && time.Since(*a.LockedAt) < time.Duration(s.lockMinutes(ctx))*time.Minute {
		return httpx.Err(409, a.LockedByName+" এখন খবরটি সম্পাদনা করছেন")
	}
	return nil
}

func (s *Server) lockArticle(w http.ResponseWriter, r *http.Request) error {
	u := auth.FromCtx(r.Context())
	a, err := s.loadArticle(r.Context(), httpx.ParamInt(r, "id"))
	if err != nil {
		return err
	}
	if err := s.checkLock(r.Context(), a, u); err != nil {
		if r.URL.Query().Get("force") != "1" || !u.Can("article.publish") {
			return err
		}
	}
	s.DB.Exec(r.Context(), `UPDATE articles SET locked_by=$2, locked_at=now() WHERE id=$1`, a.ID, u.ID)
	httpx.OK(w, map[string]any{"ok": true, "lock_minutes": s.lockMinutes(r.Context())})
	return nil
}

func (s *Server) unlockArticle(w http.ResponseWriter, r *http.Request) error {
	u := auth.FromCtx(r.Context())
	s.DB.Exec(r.Context(), `UPDATE articles SET locked_by=NULL, locked_at=NULL WHERE id=$1 AND locked_by=$2`, httpx.ParamInt(r, "id"), u.ID)
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

func (s *Server) updateArticle(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	u := auth.FromCtx(ctx)
	id := httpx.ParamInt(r, "id")
	a, err := s.loadArticle(ctx, id)
	if err != nil {
		return err
	}
	if !s.canEdit(u, a) {
		return httpx.ErrForbidden
	}
	if err := s.checkLock(ctx, a, u); err != nil {
		return err
	}
	var in ArticleInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := s.saveArticle(ctx, u, a, &in); err != nil {
		return err
	}
	if a.Status == "published" {
		s.emitArticle(ctx, id, "article.updated", false)
	}
	full, _ := s.loadArticle(ctx, id)
	httpx.OK(w, map[string]any{"article": full})
	return nil
}

func (s *Server) saveArticle(ctx context.Context, u *auth.User, prev *ArticleFull, in *ArticleInput) error {
	in.Headline = strings.TrimSpace(in.Headline)
	if in.Headline == "" {
		return httpx.Err(400, "শিরোনাম দিন")
	}
	if utf8.RuneCountInString(in.Headline) > 200 {
		return httpx.Err(400, "শিরোনাম ২০০ অক্ষরের মধ্যে রাখুন")
	}
	if !validTypes[in.Type] {
		in.Type = "news"
	}
	if in.IsBreaking && !prev.IsBreaking && !u.Can("article.publish.breaking") {
		return httpx.Err(403, "ব্রেকিং চিহ্নিত করার অনুমতি নেই")
	}
	clean := sanitizer.Sanitize(in.BodyHTML)
	text := htmlToText(clean)
	words := len(strings.Fields(text))
	minutes := words / 200
	if minutes < 1 {
		minutes = 1
	}
	slug := strings.TrimSpace(in.Slug)
	if slug == "" {
		slug = bangla.Slugify(in.Headline)
	} else {
		slug = bangla.Slugify(slug)
	}
	if in.Body == nil {
		in.Body = map[string]any{"type": "doc", "content": []any{}}
	}
	if in.Transparency == nil {
		in.Transparency = map[string]any{}
	}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Snapshot the previous version for revision history.
	if prev.Headline != "" {
		if _, err := tx.Exec(ctx, `INSERT INTO article_revisions(article_id, editor_id, headline, snapshot, note) VALUES($1,$2,$3,$4,$5)`,
			prev.ID, u.ID, prev.Headline, jsonb(prev), in.RevisionNote); err != nil {
			return err
		}
		tx.Exec(ctx, `DELETE FROM article_revisions WHERE article_id=$1 AND id NOT IN (SELECT id FROM article_revisions WHERE article_id=$1 ORDER BY id DESC LIMIT 100)`, prev.ID)
	}
	_, err = tx.Exec(ctx, `UPDATE articles SET type=$2, kicker=$3, headline=$4, subheadline=$5, summary=$6, slug=$7, body=$8, body_html=$9, body_text=$10,
		seo_title=$11, seo_desc=$12, social_title=$13, byline=$14, dateline=$15, primary_section_id=$16, featured_media_id=$17, video_url=$18, audio_media_id=$19,
		is_breaking=$20, is_sponsored=$21, comments_enabled=$22, send_push=$23, report_type=$24, transparency=$25, reading_minutes=$26, word_count=$27,
		last_editor_id=$28, locked_by=$28, locked_at=now(), updated_at=now(),
		search_tsv = setweight(to_tsvector('simple', $4), 'A') || setweight(to_tsvector('simple', $6), 'B') || setweight(to_tsvector('simple', left($10, 20000)), 'C')
		WHERE id=$1`,
		prev.ID, in.Type, strings.TrimSpace(in.Kicker), in.Headline, in.Subheadline, strings.TrimSpace(in.Summary), slug, jsonb(in.Body), clean, text,
		in.SEOTitle, in.SEODesc, in.SocialTitle, in.Byline, in.Dateline, in.PrimarySectionID, in.FeaturedMediaID, strings.TrimSpace(in.VideoURL), in.AudioMediaID,
		in.IsBreaking, in.IsSponsored, in.CommentsEnabled, in.SendPush, in.ReportType, jsonb(in.Transparency), minutes, words, u.ID)
	if err != nil {
		return err
	}
	tx.Exec(ctx, `DELETE FROM article_sections WHERE article_id=$1`, prev.ID)
	for _, sid := range in.SectionIDs {
		tx.Exec(ctx, `INSERT INTO article_sections VALUES($1,$2) ON CONFLICT DO NOTHING`, prev.ID, sid)
	}
	tx.Exec(ctx, `DELETE FROM article_tags WHERE article_id=$1`, prev.ID)
	for _, tid := range in.TagIDs {
		tx.Exec(ctx, `INSERT INTO article_tags VALUES($1,$2) ON CONFLICT DO NOTHING`, prev.ID, tid)
	}
	tx.Exec(ctx, `DELETE FROM article_locations WHERE article_id=$1`, prev.ID)
	for _, l := range in.Locations {
		// Fill parent levels from the most specific level chosen.
		if l.UpazilaID != nil && l.DistrictID == nil {
			var d int
			if tx.QueryRow(ctx, `SELECT district_id FROM upazilas WHERE id=$1`, *l.UpazilaID).Scan(&d) == nil {
				l.DistrictID = &d
			}
		}
		if l.DistrictID != nil && l.DivisionID == nil {
			var d int
			if tx.QueryRow(ctx, `SELECT division_id FROM districts WHERE id=$1`, *l.DistrictID).Scan(&d) == nil {
				l.DivisionID = &d
			}
		}
		tx.Exec(ctx, `INSERT INTO article_locations(article_id, division_id, district_id, upazila_id) VALUES($1,$2,$3,$4)`, prev.ID, l.DivisionID, l.DistrictID, l.UpazilaID)
	}
	tx.Exec(ctx, `DELETE FROM article_media WHERE article_id=$1`, prev.ID)
	for i, mid := range in.GalleryMediaIDs {
		tx.Exec(ctx, `INSERT INTO article_media(article_id, media_id, sort) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, prev.ID, mid, i)
	}
	return tx.Commit(ctx)
}

func (s *Server) submitArticle(w http.ResponseWriter, r *http.Request) error {
	u := auth.FromCtx(r.Context())
	a, err := s.loadArticle(r.Context(), httpx.ParamInt(r, "id"))
	if err != nil {
		return err
	}
	if !s.canEdit(u, a) {
		return httpx.ErrForbidden
	}
	if a.Status == "published" {
		return httpx.Err(400, "খবরটি ইতিমধ্যে প্রকাশিত")
	}
	s.DB.Exec(r.Context(), `UPDATE articles SET status='review', locked_by=NULL, locked_at=NULL, updated_at=now() WHERE id=$1`, a.ID)
	s.audit(r.Context(), r, "article.submit", "article", a.ID, nil)
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

func (s *Server) publishArticle(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	u := auth.FromCtx(ctx)
	id := httpx.ParamInt(r, "id")
	var in struct {
		ScheduledAt *time.Time `json:"scheduled_at"`
	}
	_ = httpx.Decode(r, &in)
	a, err := s.loadArticle(ctx, id)
	if err != nil {
		return err
	}
	if a.PrimarySectionID == nil {
		return httpx.Err(400, "প্রকাশের আগে বিভাগ নির্বাচন করুন")
	}
	if a.FeaturedImage != nil && s.Settings.Bool(ctx, "require_photo_credit") && strings.TrimSpace(a.FeaturedImage.Credit) == "" {
		return httpx.Err(400, "প্রধান ছবির ক্রেডিট দিন")
	}
	if a.IsBreaking && !u.Can("article.publish.breaking") {
		return httpx.Err(403, "ব্রেকিং খবর প্রকাশের অনুমতি নেই")
	}
	if in.ScheduledAt != nil && in.ScheduledAt.After(time.Now().Add(time.Minute)) {
		_, err := s.DB.Exec(ctx, `UPDATE articles SET status='scheduled', scheduled_at=$2, locked_by=NULL, locked_at=NULL, updated_at=now() WHERE id=$1`, id, in.ScheduledAt)
		if err != nil {
			return err
		}
		s.audit(ctx, r, "article.schedule", "article", id, map[string]any{"at": in.ScheduledAt})
		httpx.OK(w, map[string]any{"status": "scheduled"})
		return nil
	}
	if err := PublishNow(ctx, s.DB, id); err != nil {
		return err
	}
	s.audit(ctx, r, "article.publish", "article", id, nil)
	httpx.OK(w, map[string]any{"status": "published"})
	return nil
}

// PublishNow publishes an article and writes the outbox event in one transaction.
// Used by the API and by the scheduler in the worker.
func PublishNow(ctx context.Context, db interface {
	Begin(context.Context) (pgx.Tx, error)
}, id int64) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var breaking, sendPush, first bool
	var headline, summary string
	err = tx.QueryRow(ctx, `WITH old AS (SELECT first_published_at IS NULL AS first FROM articles WHERE id=$1)
		UPDATE articles SET status='published', published_at = CASE WHEN status='published' THEN published_at ELSE now() END,
		first_published_at = coalesce(first_published_at, now()), scheduled_at=NULL, locked_by=NULL, locked_at=NULL, updated_at=now()
		WHERE id=$1 RETURNING is_breaking, send_push, headline, summary, (SELECT first FROM old)`, id).Scan(&breaking, &sendPush, &headline, &summary, &first)
	if err != nil {
		return err
	}
	ev := events.Event{Type: "article.published", ArticleID: id, Breaking: breaking}
	if sendPush && first {
		// The worker fills in the story URL.
		ev.Push = &events.PushMsg{Title: headline, Body: summary}
	}
	if err := events.EmitTx(ctx, tx, ev); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Server) emitArticle(ctx context.Context, id int64, typ string, breaking bool) {
	s.Cache.Bump(ctx)
	_ = events.EmitPool(ctx, s.DB, events.Event{Type: typ, ArticleID: id, Breaking: breaking})
}

func (s *Server) unpublishArticle(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Reason string `json:"reason"`
	}
	_ = httpx.Decode(r, &in)
	if strings.TrimSpace(in.Reason) == "" {
		return httpx.Err(400, "অপ্রকাশের কারণ লিখুন")
	}
	id := httpx.ParamInt(r, "id")
	if _, err := s.DB.Exec(r.Context(), `UPDATE articles SET status='unpublished', updated_at=now() WHERE id=$1`, id); err != nil {
		return err
	}
	s.emitArticle(r.Context(), id, "article.unpublished", false)
	s.audit(r.Context(), r, "article.unpublish", "article", id, in)
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

func (s *Server) trashArticle(w http.ResponseWriter, r *http.Request) error {
	id := httpx.ParamInt(r, "id")
	var status string
	s.DB.QueryRow(r.Context(), `SELECT status FROM articles WHERE id=$1`, id).Scan(&status)
	s.DB.Exec(r.Context(), `UPDATE articles SET status='trashed', updated_at=now() WHERE id=$1`, id)
	if status == "published" {
		s.emitArticle(r.Context(), id, "article.unpublished", false)
	}
	s.audit(r.Context(), r, "article.trash", "article", id, nil)
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

func (s *Server) listRevisions(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.DB.Query(r.Context(), `SELECT rv.id, rv.headline, rv.note, rv.created_at, coalesce(u.name,'') FROM article_revisions rv
		LEFT JOIN staff_users u ON u.id=rv.editor_id WHERE rv.article_id=$1 ORDER BY rv.id DESC LIMIT 100`, httpx.ParamInt(r, "id"))
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int64
		var h, note, by string
		var at time.Time
		rows.Scan(&id, &h, &note, &at, &by)
		out = append(out, map[string]any{"id": id, "headline": h, "note": note, "created_at": at, "editor": by})
	}
	httpx.OK(w, out)
	return nil
}

func (s *Server) restoreRevision(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	u := auth.FromCtx(ctx)
	id := httpx.ParamInt(r, "id")
	var snap ArticleFull
	if err := s.DB.QueryRow(ctx, `SELECT snapshot FROM article_revisions WHERE id=$1 AND article_id=$2`, httpx.ParamInt(r, "rev"), id).Scan(&snap); err != nil {
		return err
	}
	cur, err := s.loadArticle(ctx, id)
	if err != nil {
		return err
	}
	if !s.canEdit(u, cur) {
		return httpx.ErrForbidden
	}
	locs := []Location{}
	for _, l := range snap.Locations {
		locs = append(locs, Location{l.DivisionID, l.DistrictID, l.UpazilaID})
	}
	in := ArticleInput{Type: snap.Type, Kicker: snap.Kicker, Headline: snap.Headline, Subheadline: snap.Subheadline, Summary: snap.Summary, Slug: snap.Slug,
		Body: snap.Body, BodyHTML: snap.BodyHTML, SEOTitle: snap.SEOTitle, SEODesc: snap.SEODesc, SocialTitle: snap.SocialTitle, Byline: snap.Byline,
		Dateline: snap.Dateline, PrimarySectionID: snap.PrimarySectionID, SectionIDs: snap.SectionIDs, TagIDs: snap.TagIDs, Locations: locs,
		FeaturedMediaID: snap.FeaturedMediaID, GalleryMediaIDs: snap.GalleryMediaIDs, VideoURL: snap.VideoURL, AudioMediaID: snap.AudioMediaID,
		IsBreaking: snap.IsBreaking, IsSponsored: snap.IsSponsored, CommentsEnabled: snap.CommentsEnabled, ReportType: snap.ReportType,
		Transparency: snap.Transparency, RevisionNote: "পুরোনো সংস্করণ ফেরানো হয়েছে"}
	if err := s.saveArticle(ctx, u, cur, &in); err != nil {
		return err
	}
	if cur.Status == "published" {
		s.emitArticle(ctx, id, "article.updated", false)
	}
	s.audit(ctx, r, "article.restore_revision", "article", id, nil)
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

func (s *Server) addCorrection(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Note string `json:"note"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if strings.TrimSpace(in.Note) == "" {
		return httpx.Err(400, "সংশোধনীর বিবরণ দিন")
	}
	id := httpx.ParamInt(r, "id")
	u := auth.FromCtx(r.Context())
	s.DB.Exec(r.Context(), `INSERT INTO corrections(article_id, note, created_by) VALUES($1,$2,$3)`, id, in.Note, u.ID)
	s.emitArticle(r.Context(), id, "article.updated", false)
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

func (s *Server) listLive(w http.ResponseWriter, r *http.Request) error {
	list, err := s.liveUpdates(r.Context(), httpx.ParamInt(r, "id"))
	if err != nil {
		return err
	}
	httpx.OK(w, list)
	return nil
}

type LiveUpdate struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	BodyHTML  string    `json:"body_html"`
	IsPinned  bool      `json:"is_pinned"`
	IsKey     bool      `json:"is_key"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Server) liveUpdates(ctx context.Context, id int64) ([]LiveUpdate, error) {
	rows, err := s.DB.Query(ctx, `SELECT l.id, l.title, l.body_html, l.is_pinned, l.is_key, coalesce(u.name,''), l.created_at FROM live_updates l
		LEFT JOIN staff_users u ON u.id=l.created_by WHERE l.article_id=$1 ORDER BY l.is_pinned DESC, l.created_at DESC LIMIT 300`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []LiveUpdate{}
	for rows.Next() {
		var l LiveUpdate
		rows.Scan(&l.ID, &l.Title, &l.BodyHTML, &l.IsPinned, &l.IsKey, &l.Author, &l.CreatedAt)
		out = append(out, l)
	}
	return out, nil
}

func (s *Server) addLive(w http.ResponseWriter, r *http.Request) error {
	var in LiveUpdate
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	id := httpx.ParamInt(r, "id")
	u := auth.FromCtx(r.Context())
	body := sanitizer.Sanitize(in.BodyHTML)
	if strings.TrimSpace(htmlToText(body)) == "" {
		return httpx.Err(400, "আপডেট লিখুন")
	}
	s.DB.Exec(r.Context(), `INSERT INTO live_updates(article_id,title,body_html,is_pinned,is_key,created_by) VALUES($1,$2,$3,$4,$5,$6)`, id, in.Title, body, in.IsPinned, in.IsKey, u.ID)
	s.DB.Exec(r.Context(), `UPDATE articles SET updated_at=now() WHERE id=$1`, id)
	s.emitArticle(r.Context(), id, "article.updated", false)
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

func (s *Server) deleteLive(w http.ResponseWriter, r *http.Request) error {
	id := httpx.ParamInt(r, "id")
	s.DB.Exec(r.Context(), `DELETE FROM live_updates WHERE id=$1 AND article_id=$2`, httpx.ParamInt(r, "lid"), id)
	s.emitArticle(r.Context(), id, "article.updated", false)
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

func toStr(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}
