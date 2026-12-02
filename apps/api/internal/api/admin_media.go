package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/sabbir073/notun-chitro/apps/api/internal/auth"
	"github.com/sabbir073/notun-chitro/apps/api/internal/httpx"
)

type MediaItem struct {
	ID        int64     `json:"id"`
	Key       string    `json:"key"`
	Kind      string    `json:"kind"`
	Mime      string    `json:"mime"`
	Size      int64     `json:"size"`
	Width     int       `json:"w"`
	Height    int       `json:"h"`
	Title     string    `json:"title"`
	Caption   string    `json:"caption"`
	Credit    string    `json:"credit"`
	Alt       string    `json:"alt"`
	FocalX    float32   `json:"fx"`
	FocalY    float32   `json:"fy"`
	Uploader  string    `json:"uploader"`
	CreatedAt time.Time `json:"created_at"`
}

const mediaSelect = `SELECT m.id, m.object_key, m.kind, m.mime, m.size_bytes, m.width, m.height, m.title, m.caption, m.credit, m.alt, m.focal_x, m.focal_y, coalesce(u.name,''), m.created_at
	FROM media m LEFT JOIN staff_users u ON u.id=m.uploaded_by`

func (s *Server) listMedia(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	page := httpx.QueryInt(r, "page", 1)
	per := 40
	args := []any{per, (page - 1) * per}
	where := "true"
	if k := q.Get("kind"); k != "" {
		args = append(args, k)
		where += " AND m.kind=$3"
	}
	if text := strings.TrimSpace(q.Get("q")); text != "" {
		args = append(args, text)
		where += " AND (m.caption || ' ' || m.credit || ' ' || m.title) ILIKE '%' || $" + itoa(len(args)) + " || '%'"
	}
	if id := httpx.QueryInt(r, "id", 0); id > 0 {
		args = append(args, id)
		where += " AND m.id=$" + itoa(len(args))
	}
	if q.Get("mine") == "1" {
		args = append(args, auth.FromCtx(r.Context()).ID)
		where += " AND m.uploaded_by=$" + itoa(len(args))
	}
	rows, err := s.DB.Query(r.Context(), mediaSelect+` WHERE `+where+` ORDER BY m.id DESC LIMIT $1 OFFSET $2`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []MediaItem{}
	for rows.Next() {
		var m MediaItem
		rows.Scan(&m.ID, &m.Key, &m.Kind, &m.Mime, &m.Size, &m.Width, &m.Height, &m.Title, &m.Caption, &m.Credit, &m.Alt, &m.FocalX, &m.FocalY, &m.Uploader, &m.CreatedAt)
		out = append(out, m)
	}
	httpx.OK(w, map[string]any{"items": out, "page": page})
	return nil
}

func (s *Server) uploadMedia(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	maxMB := int64(max0(s.Settings.Int(ctx, "max_upload_mb"), 20))
	r.Body = http.MaxBytesReader(w, r.Body, (maxMB+1)<<20)
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		return httpx.Err(400, "ফাইল আপলোড ব্যর্থ বা ফাইল অনেক বড়")
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		return httpx.Err(400, "ফাইল নির্বাচন করুন")
	}
	defer file.Close()
	credit := strings.TrimSpace(r.FormValue("credit"))
	if credit == "" {
		credit = s.Settings.String(ctx, "default_credit")
	}
	info, err := s.Media.Put(ctx, file, maxMB<<20, hdr.Filename)
	if err != nil {
		return httpx.Err(400, err.Error())
	}
	u := auth.FromCtx(ctx)
	var m MediaItem
	err = s.DB.QueryRow(ctx, `INSERT INTO media(object_key,kind,mime,size_bytes,width,height,title,caption,credit,alt,uploaded_by)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`, info.Key, info.Kind, info.Mime, info.Size, info.Width, info.Height,
		strings.TrimSpace(trimOr(r.FormValue("title"), hdr.Filename)), r.FormValue("caption"), credit, r.FormValue("alt"), u.ID).Scan(&m.ID)
	if err != nil {
		return err
	}
	s.DB.QueryRow(ctx, mediaSelect+` WHERE m.id=$1`, m.ID).Scan(&m.ID, &m.Key, &m.Kind, &m.Mime, &m.Size, &m.Width, &m.Height, &m.Title, &m.Caption, &m.Credit, &m.Alt, &m.FocalX, &m.FocalY, &m.Uploader, &m.CreatedAt)
	httpx.JSON(w, 201, m)
	return nil
}

func (s *Server) updateMedia(w http.ResponseWriter, r *http.Request) error {
	var in MediaItem
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.FocalX < 0 || in.FocalX > 1 || in.FocalY < 0 || in.FocalY > 1 {
		in.FocalX, in.FocalY = 0.5, 0.5
	}
	id := httpx.ParamInt(r, "id")
	u := auth.FromCtx(r.Context())
	cond := ""
	args := []any{id, in.Title, in.Caption, in.Credit, in.Alt, in.FocalX, in.FocalY}
	if !u.Can("media.manage") {
		args = append(args, u.ID)
		cond = " AND uploaded_by=$8"
	}
	tag, err := s.DB.Exec(r.Context(), `UPDATE media SET title=$2, caption=$3, credit=$4, alt=$5, focal_x=$6, focal_y=$7 WHERE id=$1`+cond, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return httpx.ErrForbidden
	}
	s.Cache.Bump(r.Context())
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

func (s *Server) deleteMedia(w http.ResponseWriter, r *http.Request) error {
	id := httpx.ParamInt(r, "id")
	var n int
	s.DB.QueryRow(r.Context(), `SELECT (SELECT count(*) FROM articles WHERE featured_media_id=$1 AND status<>'trashed') + (SELECT count(*) FROM article_media WHERE media_id=$1)`, id).Scan(&n)
	if n > 0 {
		return httpx.Err(409, "ছবিটি একটি বা একাধিক খবরে ব্যবহৃত হচ্ছে")
	}
	var key string
	if err := s.DB.QueryRow(r.Context(), `DELETE FROM media WHERE id=$1 RETURNING object_key`, id).Scan(&key); err != nil {
		return err
	}
	_ = s.Media.Delete(r.Context(), key)
	s.audit(r.Context(), r, "media.delete", "media", id, nil)
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}
