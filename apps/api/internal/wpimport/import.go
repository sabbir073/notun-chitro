// Package wpimport copies the published stories of a WordPress site into the
// CMS through WordPress's public REST API. The old site is only read.
//
// It can be run any number of times: stories already here are skipped, stories
// edited in WordPress since are refreshed (unless staff changed them in the
// CMS), and stories with a photo that failed are tried again.
package wpimport

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sabbir073/notun-chitro/apps/api/internal/api"
	"github.com/sabbir073/notun-chitro/apps/api/internal/bangla"
	"github.com/sabbir073/notun-chitro/apps/api/internal/events"
	"github.com/sabbir073/notun-chitro/apps/api/internal/media"
)

type Importer struct {
	Site    string // https://example.com
	DB      *pgxpool.Pool
	Media   *media.Store
	HTTP    *http.Client
	Workers int
	Limit   int // newest N stories only; 0 = all

	// unavailable is set when WordPress sends the stories itself: photos are then
	// never downloaded, and those listed here do not exist on the old site.
	unavailable map[string]bool

	sections map[string]int
	mediaMu  sync.Map // url → *sync.Mutex, so two stories never fetch the same photo twice
}

// category maps a WordPress category to a section. The first slug that exists
// in the CMS wins. A story in several categories goes to the one highest in
// this list, and is also listed under the others.
type category struct {
	wpSlug string
	slugs  []string
	also   bool // list the story here too when another category is its main one
}

var categories = []category{
	{"অপরাধ", []string{"crime"}, true},
	{"আইন-আদালত", []string{"law-courts"}, true},
	{"শিক্ষাঙ্গন", []string{"education"}, true},
	{"স্বাস্থ্য", []string{"health"}, true},
	{"খেলাধুলা", []string{"sports"}, true},
	{"বিনোদন", []string{"entertainment"}, true},
	{"কৃষি-ও-বানিজ্য", []string{"agriculture"}, true},
	{"অর্থ-ও-বাণিজ্য", []string{"economy"}, true},
	{"বিজ্ঞান-ও-প্রযুক্তি", []string{"technology"}, true},
	{"ধর্ম-ও-জীবন", []string{"religion"}, true},
	{"প্রবাস", []string{"probash"}, true},
	{"লাইফস্টাইল", []string{"lifestyle"}, true},
	{"সাহিত্য-ও-সাংস্কৃতি", []string{"literature"}, true},
	{"সম্পাদকীয়", []string{"editorial", "opinion"}, true},
	{"মতামত", []string{"opinion"}, true},
	{"জনতার-কথা", []string{"public-voice", "opinion"}, true},
	{"ফিচার-সাহিত্য", []string{"feature"}, true},
	{"বিচিত্র-খবর", []string{"odd-news", "feature"}, true},
	{"আন্তর্জাতিক", []string{"international"}, true},
	{"রাজনীতি", []string{"politics"}, true},
	{"জাতীয়", []string{"national"}, true},
	{"রাজধানী", []string{"capital", "national"}, true},
	{"সারাবাংলা", []string{"country"}, true},
	// Used on the old site beside a real category, for display.
	{"বিশেষ-প্রতিবেদন", []string{"special-report", "feature"}, false},
	{"অন্যান্য", []string{"others", "national"}, false},
	{"স্লাইডার", []string{"national"}, false},
}

const fallbackSection = "national"

// ErrBlocked means the old site's host asks visitors to prove they are human.
// The import stops at once: the host has to allow this server first.
var ErrBlocked = errors.New("the old site's host answered with a bot check instead of data; ask the host to allow this server's IP address, then run the import again")

type rendered struct {
	Rendered string `json:"rendered"`
}

type post struct {
	ID         int64    `json:"id"`
	DateGMT    string   `json:"date_gmt"`
	Modified   string   `json:"modified_gmt"`
	Slug       string   `json:"slug"`
	Title      rendered `json:"title"`
	Content    rendered `json:"content"`
	Categories []int    `json:"categories"`
	Featured   int64    `json:"featured_media"`
}

type wpMedia struct {
	ID      int64    `json:"id"`
	Source  string   `json:"source_url"`
	Alt     string   `json:"alt_text"`
	Caption rendered `json:"caption"`
}

func wpTime(s string) time.Time {
	t, _ := time.Parse("2006-01-02T15:04:05", s)
	return t
}

// fetch retries, because a small shared host often drops a request.
func (im *Importer) fetch(ctx context.Context, addr string, max int64) ([]byte, http.Header, error) {
	var last error
	for try := 0; try < 5; try++ {
		if try > 0 {
			select {
			case <-ctx.Done():
				return nil, nil, ctx.Err()
			case <-time.After(time.Duration(try*try) * 2 * time.Second):
			}
		}
		req, err := http.NewRequestWithContext(ctx, "GET", addr, nil)
		if err != nil {
			return nil, nil, err
		}
		req.Header.Set("User-Agent", "alokitosokal-import/1.0")
		resp, err := im.HTTP.Do(req)
		if err != nil {
			last = err
			continue
		}
		b, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
		resp.Body.Close()
		if ct := resp.Header.Get("Content-Type"); strings.HasPrefix(ct, "text/html") && (resp.StatusCode == 200 || resp.StatusCode == 403) {
			return nil, nil, ErrBlocked // only data and photos are ever requested
		}
		if resp.StatusCode == 404 || resp.StatusCode == 410 || resp.StatusCode == 400 {
			return nil, resp.Header, fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		if err != nil || resp.StatusCode != 200 {
			last = fmt.Errorf("HTTP %d: %v", resp.StatusCode, err)
			continue
		}
		if int64(len(b)) > max {
			return nil, nil, errors.New("file too large")
		}
		return b, resp.Header, nil
	}
	return nil, nil, last
}

func (im *Importer) list(ctx context.Context, path string, q url.Values, out any) (http.Header, error) {
	b, h, err := im.fetch(ctx, im.Site+"/wp-json/wp/v2/"+path+"?"+q.Encode(), 64<<20)
	if err != nil {
		return h, fmt.Errorf("%s: %w", path, err)
	}
	return h, json.Unmarshal(b, out)
}

func (im *Importer) loadSections(ctx context.Context) error {
	im.sections = map[string]int{}
	rows, err := im.DB.Query(ctx, `SELECT slug, id FROM sections`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var s string
		var id int
		if err := rows.Scan(&s, &id); err != nil {
			return err
		}
		im.sections[s] = id
	}
	rows.Close()
	if im.sections[fallbackSection] == 0 {
		return fmt.Errorf("section %q is missing: start the site once before importing", fallbackSection)
	}
	return nil
}

func (im *Importer) Run(ctx context.Context) error {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	im.Site = strings.TrimRight(im.Site, "/")
	if err := im.loadSections(ctx); err != nil {
		return err
	}
	catRank, err := im.loadCategories(ctx)
	if err != nil {
		return err
	}
	todo, total, err := im.pending(ctx)
	if err != nil {
		return err
	}
	slog.Info("import starts", "on_old_site", total, "to_import", len(todo))

	const batch = 20
	jobs := make(chan []int64)
	var wg sync.WaitGroup
	var done, failed, noPhoto atomic.Int64
	start := time.Now()
	for i := 0; i < im.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ids := range jobs {
				posts, pics, err := im.loadBatch(ctx, ids)
				if err != nil {
					if errors.Is(err, ErrBlocked) {
						stop(ErrBlocked)
						return
					}
					failed.Add(int64(len(ids)))
					slog.Error("batch failed", "first", ids[0], "err", err)
					continue
				}
				if len(posts) < len(ids) {
					failed.Add(int64(len(ids) - len(posts)))
					slog.Warn("stories missing from the answer", "asked", len(ids), "got", len(posts))
				}
				for _, p := range posts {
					complete, err := im.save(ctx, p, pics, catRank)
					if errors.Is(err, ErrBlocked) {
						stop(ErrBlocked)
						return
					}
					if err != nil {
						failed.Add(1)
						slog.Error("story failed", "wp_id", p.ID, "err", err)
						continue
					}
					if !complete {
						noPhoto.Add(1)
					}
					if n := done.Add(1); n%200 == 0 {
						left := time.Duration(float64(time.Since(start)) / float64(n) * float64(int64(len(todo))-n))
						slog.Info("progress", "done", n, "of", len(todo), "failed", failed.Load(), "time_left", left.Round(time.Minute).String())
					}
				}
			}
		}()
	}
feed:
	for i := 0; i < len(todo); i += batch {
		select {
		case jobs <- todo[i:min(i+batch, len(todo))]:
		case <-ctx.Done():
			break feed
		}
	}
	close(jobs)
	wg.Wait()
	if done.Load() > 0 {
		// One event clears every cache layer.
		if err := events.EmitPool(context.WithoutCancel(ctx), im.DB, events.Event{Type: "section.changed", Paths: []string{"/", "/latest"}}); err != nil {
			return err
		}
	}
	slog.Info("import finished", "imported", done.Load(), "failed", failed.Load(), "photo_missing", noPhoto.Load(), "took", time.Since(start).Round(time.Second).String())
	if errors.Is(context.Cause(ctx), ErrBlocked) {
		return ErrBlocked
	}
	if ctx.Err() != nil {
		return errors.New("stopped before the end; run again to continue")
	}
	if failed.Load() > 0 {
		return fmt.Errorf("%d stories failed; run again to retry them", failed.Load())
	}
	return nil
}

// loadCategories returns WordPress category id → position in the categories list.
func (im *Importer) loadCategories(ctx context.Context) (map[int]int, error) {
	all := map[int]string{}
	for page := 1; ; page++ {
		var cats []struct {
			ID   int    `json:"id"`
			Slug string `json:"slug"`
		}
		if _, err := im.list(ctx, "categories", url.Values{"per_page": {"100"}, "page": {strconv.Itoa(page)}, "_fields": {"id,slug"}}, &cats); err != nil {
			return nil, err
		}
		for _, c := range cats {
			all[c.ID] = c.Slug
		}
		if len(cats) < 100 {
			return rankCategories(all), nil
		}
	}
}

func rankCategories(all map[int]string) map[int]int {
	bySlug := map[string]int{}
	for i, c := range categories {
		bySlug[bangla.JoinNukta(c.wpSlug)] = i
	}
	out := map[int]int{}
	for id, s := range all {
		slug, _ := url.PathUnescape(s)
		if i, ok := bySlug[bangla.JoinNukta(slug)]; ok {
			out[id] = i
		} else {
			slog.Debug("category without a section, its stories go to "+fallbackSection, "category", slug)
		}
	}
	return out
}

type state struct {
	modified time.Time
	complete bool
}

type states map[int64]state

func (h states) needs(id int64, modified time.Time) bool {
	s, ok := h[id]
	return !ok || !s.complete || modified.After(s.modified)
}

// loadStates tells which stories are already here; ids nil means all.
func loadStates(ctx context.Context, db *pgxpool.Pool, ids []int64) (states, error) {
	have := states{}
	rows, err := db.Query(ctx, `SELECT wp_id, modified_at, complete FROM legacy_articles WHERE $1::bigint[] IS NULL OR wp_id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var s state
		if err := rows.Scan(&id, &s.modified, &s.complete); err != nil {
			return nil, err
		}
		have[id] = s
	}
	return have, rows.Err()
}

// pending lists the stories to fetch, newest first.
func (im *Importer) pending(ctx context.Context) ([]int64, int, error) {
	have, err := loadStates(ctx, im.DB, nil)
	if err != nil {
		return nil, 0, err
	}
	todo := []int64{}
	seen := map[int64]bool{}
	for page, pages := 1, 1; page <= pages; page++ {
		var ps []post
		h, err := im.list(ctx, "posts", url.Values{"per_page": {"100"}, "page": {strconv.Itoa(page)}, "orderby": {"date"}, "order": {"desc"}, "_fields": {"id,modified_gmt"}}, &ps)
		if err != nil {
			return nil, 0, err
		}
		pages, _ = strconv.Atoi(h.Get("X-WP-TotalPages"))
		for _, p := range ps {
			if seen[p.ID] {
				continue // a story published while listing shifts the pages
			}
			seen[p.ID] = true
			if have.needs(p.ID, wpTime(p.Modified)) {
				todo = append(todo, p.ID)
			}
			if im.Limit > 0 && len(seen) >= im.Limit {
				return todo, len(seen), nil
			}
		}
	}
	return todo, len(seen), nil
}

func joinIDs(ids []int64) string {
	s := make([]string, len(ids))
	for i, id := range ids {
		s[i] = strconv.FormatInt(id, 10)
	}
	return strings.Join(s, ",")
}

func (im *Importer) loadBatch(ctx context.Context, ids []int64) ([]post, map[int64]wpMedia, error) {
	var posts []post
	if _, err := im.list(ctx, "posts", url.Values{"include": {joinIDs(ids)}, "per_page": {"100"}, "_fields": {"id,date_gmt,modified_gmt,slug,title,content,categories,featured_media"}}, &posts); err != nil {
		return nil, nil, err
	}
	pics := map[int64]wpMedia{}
	want := []int64{}
	for _, p := range posts {
		if p.Featured > 0 {
			want = append(want, p.Featured)
		}
	}
	if len(want) > 0 {
		var ms []wpMedia
		if _, err := im.list(ctx, "media", url.Values{"include": {joinIDs(want)}, "per_page": {"100"}, "_fields": {"id,source_url,alt_text,caption"}}, &ms); err != nil {
			return nil, nil, err
		}
		for _, m := range ms {
			pics[m.ID] = m
		}
	}
	return posts, pics, nil
}

var sizeSuffix = regexp.MustCompile(`-\d+x\d+(\.\w+)$`)

type picture struct {
	id  int64
	key string
}

// picture copies one photo into the media library, once per address.
func (im *Importer) picture(ctx context.Context, addr, caption, alt string) (*picture, error) {
	mu, _ := im.mediaMu.LoadOrStore(addr, &sync.Mutex{})
	mu.(*sync.Mutex).Lock()
	defer mu.(*sync.Mutex).Unlock()
	var p picture
	err := im.DB.QueryRow(ctx, `SELECT m.id, m.object_key FROM legacy_media l JOIN media m ON m.id=l.media_id WHERE l.url=$1`, addr).Scan(&p.id, &p.key)
	if err == nil {
		return &p, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if im.unavailable != nil {
		if im.unavailable[addr] {
			return nil, errors.New("not on the old site")
		}
		return nil, missingPhoto(addr)
	}
	b, _, err := im.fetch(ctx, addr, 25<<20)
	if err != nil {
		return nil, err
	}
	return im.storePicture(ctx, addr, caption, alt, b)
}

func (im *Importer) storePicture(ctx context.Context, addr, caption, alt string, b []byte) (*picture, error) {
	var p picture
	info, err := im.Media.Put(ctx, strings.NewReader(string(b)), 25<<20, addr)
	if err != nil {
		return nil, err
	}
	if info.Kind != "image" {
		im.Media.Delete(ctx, info.Key)
		return nil, fmt.Errorf("not a picture: %s", info.Mime)
	}
	tx, err := im.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	p.key = info.Key
	if err := tx.QueryRow(ctx, `INSERT INTO media(object_key,kind,mime,size_bytes,width,height,caption,alt) VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		info.Key, info.Kind, info.Mime, info.Size, info.Width, info.Height, caption, alt).Scan(&p.id); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO legacy_media(url, media_id) VALUES($1,$2)`, addr, p.id); err != nil {
		return nil, err
	}
	return &p, tx.Commit(ctx)
}

// bodyPicture imports a photo used inside a story. Photos on other sites are left out:
// they were pasted from Facebook and mail and no longer open.
func (im *Importer) bodyPicture(ctx context.Context, src string) (*picture, error) {
	base, _ := url.Parse(im.Site + "/")
	u, err := base.Parse(src)
	if err != nil || !sameHost(u, im.Site) || !strings.HasPrefix(u.Path, "/wp-content/") {
		return nil, nil
	}
	b, _ := url.Parse(im.Site)
	u.Scheme, u.Host, u.RawQuery, u.Fragment = b.Scheme, b.Host, "", ""
	small := *u
	u.RawPath = ""
	u.Path = sizeSuffix.ReplaceAllString(u.Path, "$1") // the original instead of a resized copy
	p, err := im.picture(ctx, u.String(), "", "")
	var missing missingPhoto
	if err != nil && !errors.As(err, &missing) && u.String() != small.String() {
		p, err = im.picture(ctx, small.String(), "", "")
	}
	return p, err
}

func shorten(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	s = string(r[:max])
	if i := strings.LastIndex(s, " "); i > 0 {
		s = s[:i]
	}
	return strings.TrimRight(s, " ,;:-") + "…"
}

func (im *Importer) placeSections(cats []int, rank map[int]int) (int, []int) {
	best := -1
	for _, c := range cats {
		if i, ok := rank[c]; ok && (best < 0 || i < best) {
			best = i
		}
	}
	find := func(i int) int {
		for _, s := range categories[i].slugs {
			if id := im.sections[s]; id > 0 {
				return id
			}
		}
		return im.sections[fallbackSection]
	}
	if best < 0 {
		return im.sections[fallbackSection], nil
	}
	main := find(best)
	other := []int{}
	for _, c := range cats {
		if i, ok := rank[c]; ok && categories[i].also {
			if id := find(i); id != main {
				other = append(other, id)
			}
		}
	}
	return main, other
}

// save writes one story. It reports false when a photo is still missing.
func (im *Importer) save(ctx context.Context, p post, pics map[int64]wpMedia, rank map[int]int) (bool, error) {
	complete := true
	var missing missingPhotos
	note := func(err error) bool { // collects photos WordPress still has to send
		var m missingPhoto
		if errors.As(err, &m) {
			missing = append(missing, string(m))
			return true
		}
		return false
	}
	var featured *int64
	featuredKey := ""
	if p.Featured > 0 {
		m, ok := pics[p.Featured]
		if ok { // otherwise the photo was deleted from WordPress
			pic, err := im.picture(ctx, m.Source, api.HTMLToText(m.Caption.Rendered), m.Alt)
			if errors.Is(err, ErrBlocked) {
				return false, err
			}
			if note(err) {
			} else if err != nil {
				complete = false
				slog.Warn("photo skipped", "wp_id", p.ID, "url", m.Source, "err", err)
			} else {
				featured, featuredKey = &pic.id, pic.key
				if im.unavailable != nil { // sent without its caption
					if _, err := im.DB.Exec(ctx, `UPDATE media SET caption=$2, alt=$3 WHERE id=$1 AND caption='' AND alt=''`, pic.id, api.HTMLToText(m.Caption.Rendered), m.Alt); err != nil {
						return false, err
					}
				}
			}
		}
	}
	var blocked error
	body, err := Clean(p.Content.Rendered, im.Site, func(src string) string {
		pic, err := im.bodyPicture(ctx, src)
		if errors.Is(err, ErrBlocked) {
			blocked = err
		}
		if note(err) {
			return ""
		}
		if err != nil {
			complete = false
			slog.Warn("photo skipped", "wp_id", p.ID, "url", src, "err", err)
		}
		if pic == nil || pic.key == featuredKey { // the main photo already stands above the text
			return ""
		}
		return "/img/insecure/rs:fit:1200:0/" + base64.RawURLEncoding.EncodeToString([]byte("s3://media/"+pic.key))
	})
	if err == nil {
		err = blocked
	}
	if err != nil {
		return false, err
	}
	if len(missing) > 0 {
		return false, missing
	}
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	body = api.SanitizeHTML(body)
	text := api.HTMLToText(body)
	words := len(strings.Fields(text))
	title := strings.TrimSpace(html.UnescapeString(anyTag.ReplaceAllString(p.Title.Rendered, "")))
	if title == "" {
		title = shorten(text, 90)
	}
	if title == "" {
		title = "শিরোনামহীন"
	}
	wpSlug, err := url.PathUnescape(p.Slug)
	if err != nil {
		wpSlug = p.Slug
	}
	published, modified := wpTime(p.DateGMT), wpTime(p.Modified)
	if published.IsZero() {
		return false, fmt.Errorf("no publish date")
	}
	section, others := im.placeSections(p.Categories, rank)
	typ := "news"
	if section == im.sections["opinion"] {
		typ = "opinion"
	}

	tx, err := im.DB.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	var id int64
	var edited bool
	err = tx.QueryRow(ctx, `SELECT a.id, a.last_editor_id IS NOT NULL OR a.status <> 'published' FROM legacy_articles l JOIN articles a ON a.id=l.article_id WHERE l.wp_id=$1 FOR UPDATE`, p.ID).Scan(&id, &edited)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		err = tx.QueryRow(ctx, `INSERT INTO articles(slug, headline, status) VALUES($1,$2,'draft') RETURNING id`, bangla.Slugify(title), title).Scan(&id)
		if err != nil {
			return false, err
		}
	case err != nil:
		return false, err
	}
	if !edited {
		// Bodies repeat nothing in "summary": the site prints the summary above the text.
		if _, err := tx.Exec(ctx, `UPDATE articles SET type=$2, headline=$3::text, body_html=$4, body_text=$5::text, seo_desc=$6, primary_section_id=$7,
			featured_media_id=coalesce($8, featured_media_id), status='published', published_at=$9::timestamptz, first_published_at=$9::timestamptz, updated_at=greatest($10::timestamptz, $9::timestamptz), reading_minutes=$11, word_count=$12,
			search_tsv = setweight(to_tsvector('simple', $3::text), 'A') || setweight(to_tsvector('simple', left($5::text, 20000)), 'C') WHERE id=$1`,
			id, typ, title, body, text, shorten(text, 180), section, featured, published, modified, max(1, words/200), words); err != nil {
			return false, err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM article_sections WHERE article_id=$1`, id); err != nil {
			return false, err
		}
		for _, s := range others {
			if _, err := tx.Exec(ctx, `INSERT INTO article_sections VALUES($1,$2) ON CONFLICT DO NOTHING`, id, s); err != nil {
				return false, err
			}
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO legacy_articles(wp_id, slug, article_id, modified_at, complete) VALUES($1,$2,$3,$4,$5)
		ON CONFLICT (wp_id) DO UPDATE SET slug=EXCLUDED.slug, modified_at=EXCLUDED.modified_at, complete=EXCLUDED.complete`, p.ID, bangla.JoinNukta(wpSlug), id, modified, complete || edited); err != nil {
		return false, err
	}
	return complete, tx.Commit(ctx)
}
