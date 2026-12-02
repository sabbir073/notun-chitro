package api

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type Image struct {
	ID      int64   `json:"id"`
	Key     string  `json:"key"`
	Width   int     `json:"w"`
	Height  int     `json:"h"`
	FocalX  float32 `json:"fx"`
	FocalY  float32 `json:"fy"`
	Caption string  `json:"caption,omitempty"`
	Credit  string  `json:"credit,omitempty"`
	Alt     string  `json:"alt,omitempty"`
}

type SectionRef struct {
	ID   int    `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type Card struct {
	ID             int64       `json:"id"`
	Slug           string      `json:"slug"`
	Type           string      `json:"type"`
	Kicker         string      `json:"kicker,omitempty"`
	Headline       string      `json:"headline"`
	Summary        string      `json:"summary,omitempty"`
	Byline         string      `json:"byline,omitempty"`
	Section        *SectionRef `json:"section,omitempty"`
	Image          *Image      `json:"image,omitempty"`
	VideoURL       string      `json:"video_url,omitempty"`
	IsBreaking     bool        `json:"is_breaking,omitempty"`
	IsSponsored    bool        `json:"is_sponsored,omitempty"`
	ReadingMinutes int         `json:"reading_minutes"`
	PublishedAt    *time.Time  `json:"published_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
	Event          *struct {
		Slug string `json:"slug"`
		Name string `json:"name"`
	} `json:"event,omitempty"`
	MediaCount int `json:"media_count,omitempty"`
}

// cardSelect returns article cards; extra WHERE/ORDER is appended by callers.
const cardSelect = `
SELECT a.id, a.slug, a.type, a.kicker, a.headline, a.summary, a.byline, a.video_url, a.is_breaking, a.is_sponsored,
       a.reading_minutes, a.published_at, a.updated_at,
       s.id, s.slug, s.name,
       m.id, m.object_key, m.width, m.height, m.focal_x, m.focal_y, m.caption, m.credit, m.alt,
       ev.slug, ev.name,
       (SELECT count(*) FROM article_media am WHERE am.article_id=a.id)
FROM articles a
LEFT JOIN sections s ON s.id = a.primary_section_id
LEFT JOIN media m ON m.id = a.featured_media_id
LEFT JOIN LATERAL (SELECT t.slug, t.name FROM article_tags at JOIN tags t ON t.id=at.tag_id WHERE at.article_id=a.id AND t.kind='event' LIMIT 1) ev ON true
`

func scanCards(rows pgx.Rows) ([]Card, error) {
	defer rows.Close()
	out := []Card{}
	for rows.Next() {
		var c Card
		var sid *int
		var sslug, sname *string
		var mid *int64
		var mkey, mcap, mcred, malt *string
		var mw, mh *int
		var fx, fy *float32
		var evSlug, evName *string
		if err := rows.Scan(&c.ID, &c.Slug, &c.Type, &c.Kicker, &c.Headline, &c.Summary, &c.Byline, &c.VideoURL, &c.IsBreaking, &c.IsSponsored,
			&c.ReadingMinutes, &c.PublishedAt, &c.UpdatedAt, &sid, &sslug, &sname,
			&mid, &mkey, &mw, &mh, &fx, &fy, &mcap, &mcred, &malt, &evSlug, &evName, &c.MediaCount); err != nil {
			return nil, err
		}
		if sid != nil {
			c.Section = &SectionRef{ID: *sid, Slug: *sslug, Name: *sname}
		}
		if mid != nil {
			c.Image = &Image{ID: *mid, Key: *mkey, Width: *mw, Height: *mh, FocalX: *fx, FocalY: *fy, Caption: *mcap, Credit: *mcred, Alt: *malt}
		}
		if evSlug != nil {
			c.Event = &struct {
				Slug string `json:"slug"`
				Name string `json:"name"`
			}{*evSlug, *evName}
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

const published = ` a.status='published' AND a.published_at <= now() `

func (s *Server) cards(ctx context.Context, where string, args ...any) ([]Card, error) {
	rows, err := s.DB.Query(ctx, cardSelect+" WHERE "+where, args...)
	if err != nil {
		return nil, err
	}
	return scanCards(rows)
}

// latestCards returns the newest published cards, optionally in a section
// (including its child sections), excluding ids already used on a page.
func (s *Server) latestCards(ctx context.Context, sectionID int, limit, offset int, exclude []int64) ([]Card, error) {
	if exclude == nil {
		exclude = []int64{}
	}
	if sectionID > 0 {
		return s.cards(ctx, published+` AND NOT (a.id = ANY($4)) AND (a.primary_section_id IN (SELECT id FROM sections WHERE id=$1 OR parent_id=$1)
			OR EXISTS (SELECT 1 FROM article_sections x WHERE x.article_id=a.id AND x.section_id=$1))
			ORDER BY a.published_at DESC LIMIT $2 OFFSET $3`, sectionID, limit, offset, exclude)
	}
	return s.cards(ctx, published+` AND NOT (a.id = ANY($3)) ORDER BY a.published_at DESC LIMIT $1 OFFSET $2`, limit, offset, exclude)
}

func (s *Server) cardsByIDs(ctx context.Context, ids []int64) (map[int64]Card, error) {
	out := map[int64]Card{}
	if len(ids) == 0 {
		return out, nil
	}
	list, err := s.cards(ctx, published+` AND a.id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	for _, c := range list {
		out[c.ID] = c
	}
	return out, nil
}

func (s *Server) popularCards(ctx context.Context, hours, limit int) ([]Card, error) {
	list, err := s.cards(ctx, published+` AND a.id IN (
		SELECT article_id FROM article_stats_daily WHERE day >= (now() - make_interval(hours => $1))::date
		GROUP BY article_id ORDER BY sum(views) DESC LIMIT $2)`, hours, limit)
	if err != nil {
		return nil, err
	}
	if len(list) < limit {
		more, err := s.cards(ctx, published+` AND a.published_at > now() - interval '7 days' ORDER BY a.view_count DESC, a.published_at DESC LIMIT $1`, limit)
		if err != nil {
			return nil, err
		}
		seen := map[int64]bool{}
		for _, c := range list {
			seen[c.ID] = true
		}
		for _, c := range more {
			if len(list) >= limit {
				break
			}
			if !seen[c.ID] {
				list = append(list, c)
			}
		}
	}
	return list, nil
}

func jsonb(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func trimOr(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}
