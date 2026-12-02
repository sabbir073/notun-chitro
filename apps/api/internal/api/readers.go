package api

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/sabbir073/notun-chitro/apps/api/internal/auth"
	"github.com/sabbir073/notun-chitro/apps/api/internal/httpx"
	mailer "github.com/sabbir073/notun-chitro/apps/api/internal/mail"
	"github.com/sabbir073/notun-chitro/apps/api/internal/secure"
)

const readerCookie = "nc_reader"

type Reader struct {
	ID         int64  `json:"id"`
	Email      string `json:"email"`
	Name       string `json:"name"`
	Avatar     string `json:"avatar_url"`
	DistrictID *int   `json:"district_id"`
	UpazilaID  *int   `json:"upazila_id"`
	Interests  []int  `json:"interests"`
	HasPass    bool   `json:"has_password"`
}

func (s *Server) readerRoutes(r chi.Router) {
	r.Use(noStore)
	r.Get("/me", httpx.H(s.readerMe))
	r.Get("/cards", httpx.H(s.pubCardsByIDs))
	r.Get("/for-you", httpx.H(s.pubForYou))
	r.Group(func(r chi.Router) {
		r.Use(csrfGuard)
		r.Post("/auth/register", httpx.H(s.readerRegister))
		r.Post("/auth/login", httpx.H(s.readerLogin))
		r.Post("/auth/google", httpx.H(s.readerGoogle))
		r.Post("/auth/logout", httpx.H(s.readerLogout))
		r.Post("/auth/forgot", httpx.H(s.readerForgot))
		r.Post("/auth/reset", httpx.H(s.readerReset))
		r.Put("/me", httpx.H(s.readerUpdate))
		r.Post("/me/password", httpx.H(s.readerPassword))
		r.Get("/me/saved", httpx.H(s.readerSaved))
		r.Post("/me/saved/sync", httpx.H(s.readerSavedSync))
		r.Put("/me/saved/{id}", httpx.H(s.readerSave))
		r.Delete("/me/saved/{id}", httpx.H(s.readerUnsave))
	})
}

func (s *Server) rateLimit(ctx context.Context, key string, limit int, window time.Duration) error {
	rdb := s.Cache.Redis()
	n, err := rdb.Incr(ctx, "rl:"+key).Result()
	if err != nil {
		return nil // never block readers because Redis is down
	}
	if n == 1 {
		rdb.Expire(ctx, "rl:"+key, window)
	}
	if int(n) > limit {
		return httpx.Err(429, "অনেক বেশি অনুরোধ। কিছুক্ষণ পরে চেষ্টা করুন।")
	}
	return nil
}

// reader returns the logged-in reader or nil.
func (s *Server) reader(r *http.Request) *Reader {
	c, err := r.Cookie(readerCookie)
	if err != nil || c.Value == "" {
		return nil
	}
	var rd Reader
	var ints []int32
	err = s.DB.QueryRow(r.Context(), `SELECT r.id, r.email, r.name, r.avatar_url, r.district_id, r.upazila_id, r.interests, r.password_hash<>''
		FROM reader_sessions s JOIN readers r ON r.id=s.reader_id WHERE s.token_hash=$1 AND s.expires_at>now() AND r.is_active`,
		secure.HashToken(c.Value)).Scan(&rd.ID, &rd.Email, &rd.Name, &rd.Avatar, &rd.DistrictID, &rd.UpazilaID, &ints, &rd.HasPass)
	if err != nil {
		return nil
	}
	rd.Interests = []int{}
	for _, i := range ints {
		rd.Interests = append(rd.Interests, int(i))
	}
	return &rd
}

func (s *Server) requireReader(r *http.Request) (*Reader, error) {
	if rd := s.reader(r); rd != nil {
		return rd, nil
	}
	return nil, httpx.Err(401, "লগইন করুন")
}

func (s *Server) readerSession(ctx context.Context, w http.ResponseWriter, id int64) error {
	token := secure.RandomToken(32)
	exp := time.Now().Add(30 * 24 * time.Hour)
	if _, err := s.DB.Exec(ctx, `INSERT INTO reader_sessions(token_hash,reader_id,expires_at) VALUES($1,$2,$3)`, secure.HashToken(token), id, exp); err != nil {
		return err
	}
	s.DB.Exec(ctx, `UPDATE readers SET last_login_at=now() WHERE id=$1`, id)
	http.SetCookie(w, &http.Cookie{Name: readerCookie, Value: token, Path: "/", HttpOnly: true, Secure: s.Cfg.CookieSecure, SameSite: http.SameSiteLaxMode, Expires: exp})
	return nil
}

func (s *Server) readerLoginOn(ctx context.Context) error {
	if !s.Settings.Bool(ctx, "reader_login_enabled") {
		return httpx.Err(403, "পাঠক লগইন বন্ধ আছে")
	}
	return nil
}

func validEmail(e string) bool {
	a, err := mail.ParseAddress(e)
	return err == nil && a.Address == e && strings.Contains(e, ".") && len(e) <= 200
}

func (s *Server) readerRegister(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if err := s.readerLoginOn(ctx); err != nil {
		return err
	}
	var in struct{ Name, Email, Password string }
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Name, in.Email = strings.TrimSpace(in.Name), strings.ToLower(strings.TrimSpace(in.Email))
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 60 {
		return httpx.Err(400, "আপনার নাম লিখুন")
	}
	if !validEmail(in.Email) {
		return httpx.Err(400, "সঠিক ইমেইল ঠিকানা দিন")
	}
	if utf8.RuneCountInString(in.Password) < 8 {
		return httpx.Err(400, "পাসওয়ার্ড কমপক্ষে ৮ অক্ষরের হতে হবে")
	}
	if err := s.rateLimit(ctx, "reg:"+auth.ClientIP(r), 10, time.Hour); err != nil {
		return err
	}
	var id int64
	err := s.DB.QueryRow(ctx, `INSERT INTO readers(email,name,password_hash) VALUES($1,$2,$3) ON CONFLICT (email) DO NOTHING RETURNING id`,
		in.Email, in.Name, auth.HashPassword(in.Password)).Scan(&id)
	if err != nil {
		return httpx.Err(409, "এই ইমেইলে আগে থেকেই অ্যাকাউন্ট আছে। লগইন করুন।")
	}
	if err := s.readerSession(ctx, w, id); err != nil {
		return err
	}
	httpx.OK(w, map[string]any{"ok": true})
	return nil
}

func (s *Server) readerLogin(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if err := s.readerLoginOn(ctx); err != nil {
		return err
	}
	var in struct{ Email, Password string }
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if err := s.rateLimit(ctx, "login:"+auth.ClientIP(r), 20, 15*time.Minute); err != nil {
		return err
	}
	if err := s.rateLimit(ctx, "login:"+in.Email, 8, 15*time.Minute); err != nil {
		return err
	}
	var id int64
	var hash string
	err := s.DB.QueryRow(ctx, `SELECT id, password_hash FROM readers WHERE email=$1 AND is_active`, in.Email).Scan(&id, &hash)
	if err != nil || hash == "" || !auth.CheckPassword(hash, in.Password) {
		if err != nil {
			auth.CheckPassword("$argon2id$v=19$m=65536,t=2,p=2$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaGhhc2hoYXNoaGFzaA", in.Password)
		}
		return httpx.Err(401, "ইমেইল বা পাসওয়ার্ড সঠিক নয়")
	}
	if err := s.readerSession(ctx, w, id); err != nil {
		return err
	}
	httpx.OK(w, map[string]any{"ok": true})
	return nil
}

// readerGoogle signs a reader in with a Google Identity Services ID token.
func (s *Server) readerGoogle(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if err := s.readerLoginOn(ctx); err != nil {
		return err
	}
	clientID := s.Settings.String(ctx, "google_client_id")
	if clientID == "" {
		return httpx.Err(400, "Google লগইন চালু করা হয়নি")
	}
	var in struct{ Credential string }
	if err := httpx.Decode(r, &in); err != nil || in.Credential == "" {
		return httpx.Err(400, "অবৈধ অনুরোধ")
	}
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(cctx, "GET", "https://oauth2.googleapis.com/tokeninfo?id_token="+url.QueryEscape(in.Credential), nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return httpx.Err(502, "Google যাচাই করা যায়নি")
	}
	defer resp.Body.Close()
	var info struct {
		Aud, Sub, Email, Name, Picture string
		EmailVerified                  string `json:"email_verified"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&info) != nil || info.Aud != clientID || info.Sub == "" || info.EmailVerified != "true" {
		return httpx.Err(401, "Google লগইন যাচাই ব্যর্থ")
	}
	info.Email = strings.ToLower(info.Email)
	var id int64
	err = s.DB.QueryRow(ctx, `INSERT INTO readers(email,name,google_sub,avatar_url) VALUES($1,$2,$3,$4)
		ON CONFLICT (email) DO UPDATE SET google_sub=EXCLUDED.google_sub, avatar_url=CASE WHEN readers.avatar_url='' THEN EXCLUDED.avatar_url ELSE readers.avatar_url END
		RETURNING id`, info.Email, trimOr(info.Name, strings.Split(info.Email, "@")[0]), info.Sub, info.Picture).Scan(&id)
	if err != nil {
		return err
	}
	if err := s.readerSession(ctx, w, id); err != nil {
		return err
	}
	httpx.OK(w, map[string]any{"ok": true})
	return nil
}

func (s *Server) readerLogout(w http.ResponseWriter, r *http.Request) error {
	if c, err := r.Cookie(readerCookie); err == nil {
		s.DB.Exec(r.Context(), `DELETE FROM reader_sessions WHERE token_hash=$1`, secure.HashToken(c.Value))
	}
	http.SetCookie(w, &http.Cookie{Name: readerCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	httpx.OK(w, map[string]any{"ok": true})
	return nil
}

func (s *Server) mailConfig(ctx context.Context) mailer.Config {
	return mailer.Config{Host: s.Settings.String(ctx, "smtp_host"), Port: s.Settings.Int(ctx, "smtp_port"), User: s.Settings.String(ctx, "smtp_user"),
		Password: s.Settings.String(ctx, "smtp_password"), From: s.Settings.String(ctx, "smtp_from")}
}

func (s *Server) readerForgot(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var in struct{ Email string }
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if err := s.rateLimit(ctx, "forgot:"+auth.ClientIP(r), 5, time.Hour); err != nil {
		return err
	}
	cfg := s.mailConfig(ctx)
	if cfg.Host == "" {
		return httpx.Err(503, "ইমেইল পাঠানোর ব্যবস্থা এখনো চালু হয়নি। অনুগ্রহ করে আমাদের সাথে যোগাযোগ করুন।")
	}
	var id int64
	if s.DB.QueryRow(ctx, `SELECT id FROM readers WHERE email=$1 AND is_active`, in.Email).Scan(&id) == nil {
		token := secure.RandomToken(32)
		s.DB.Exec(ctx, `UPDATE readers SET reset_token_hash=$2, reset_expires_at=now()+interval '1 hour' WHERE id=$1`, id, secure.HashToken(token))
		site := strings.TrimRight(s.Settings.String(ctx, "site_url"), "/")
		name := s.Settings.String(ctx, "site_name")
		link := site + "/login?reset=" + token
		body := fmt.Sprintf(`<p>%s-এ আপনার পাসওয়ার্ড নতুন করে সেট করতে নিচের লিংকে যান। লিংকটি ১ ঘণ্টা কার্যকর থাকবে।</p><p><a href="%s">%s</a></p><p>আপনি অনুরোধ না করে থাকলে এই ইমেইলটি উপেক্ষা করুন।</p>`,
			html.EscapeString(name), link, link)
		go mailer.Send(context.Background(), cfg, in.Email, name+": পাসওয়ার্ড রিসেট", body)
	}
	// Same answer whether or not the address exists.
	httpx.OK(w, map[string]any{"ok": true})
	return nil
}

func (s *Server) readerReset(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var in struct{ Token, Password string }
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if utf8.RuneCountInString(in.Password) < 8 {
		return httpx.Err(400, "পাসওয়ার্ড কমপক্ষে ৮ অক্ষরের হতে হবে")
	}
	var id int64
	err := s.DB.QueryRow(ctx, `UPDATE readers SET password_hash=$2, reset_token_hash=NULL, reset_expires_at=NULL
		WHERE reset_token_hash=$1 AND reset_expires_at>now() RETURNING id`, secure.HashToken(in.Token), auth.HashPassword(in.Password)).Scan(&id)
	if err != nil || in.Token == "" {
		return httpx.Err(400, "লিংকটির মেয়াদ শেষ বা সঠিক নয়")
	}
	s.DB.Exec(ctx, `DELETE FROM reader_sessions WHERE reader_id=$1`, id)
	if err := s.readerSession(ctx, w, id); err != nil {
		return err
	}
	httpx.OK(w, map[string]any{"ok": true})
	return nil
}

func (s *Server) readerMe(w http.ResponseWriter, r *http.Request) error {
	rd := s.reader(r)
	if rd == nil {
		httpx.OK(w, map[string]any{"reader": nil, "saved": []int64{}})
		return nil
	}
	saved := []int64{}
	rows, _ := s.DB.Query(r.Context(), `SELECT article_id FROM reader_saved WHERE reader_id=$1 ORDER BY created_at DESC LIMIT 500`, rd.ID)
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		saved = append(saved, id)
	}
	rows.Close()
	httpx.OK(w, map[string]any{"reader": rd, "saved": saved})
	return nil
}

func (s *Server) readerUpdate(w http.ResponseWriter, r *http.Request) error {
	rd, err := s.requireReader(r)
	if err != nil {
		return err
	}
	var in struct {
		Name       string `json:"name"`
		DistrictID *int   `json:"district_id"`
		UpazilaID  *int   `json:"upazila_id"`
		Interests  []int  `json:"interests"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 60 {
		return httpx.Err(400, "আপনার নাম লিখুন")
	}
	if len(in.Interests) > 40 {
		in.Interests = in.Interests[:40]
	}
	if in.Interests == nil {
		in.Interests = []int{}
	}
	if in.DistrictID != nil && *in.DistrictID == 0 {
		in.DistrictID = nil
	}
	if in.UpazilaID != nil && *in.UpazilaID == 0 {
		in.UpazilaID = nil
	}
	if _, err := s.DB.Exec(r.Context(), `UPDATE readers SET name=$2, district_id=$3, upazila_id=$4, interests=$5 WHERE id=$1`, rd.ID, in.Name, in.DistrictID, in.UpazilaID, in.Interests); err != nil {
		return httpx.Err(400, "তথ্য সংরক্ষণ করা যায়নি")
	}
	httpx.OK(w, map[string]any{"ok": true})
	return nil
}

func (s *Server) readerPassword(w http.ResponseWriter, r *http.Request) error {
	rd, err := s.requireReader(r)
	if err != nil {
		return err
	}
	var in struct{ Current, Password string }
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if utf8.RuneCountInString(in.Password) < 8 {
		return httpx.Err(400, "পাসওয়ার্ড কমপক্ষে ৮ অক্ষরের হতে হবে")
	}
	var hash string
	s.DB.QueryRow(r.Context(), `SELECT password_hash FROM readers WHERE id=$1`, rd.ID).Scan(&hash)
	if hash != "" && !auth.CheckPassword(hash, in.Current) {
		return httpx.Err(400, "বর্তমান পাসওয়ার্ড সঠিক নয়")
	}
	s.DB.Exec(r.Context(), `UPDATE readers SET password_hash=$2 WHERE id=$1`, rd.ID, auth.HashPassword(in.Password))
	httpx.OK(w, map[string]any{"ok": true})
	return nil
}

func (s *Server) readerSaved(w http.ResponseWriter, r *http.Request) error {
	rd, err := s.requireReader(r)
	if err != nil {
		return err
	}
	items, err := s.cards(r.Context(), published+` AND a.id IN (SELECT article_id FROM reader_saved WHERE reader_id=$1)
		ORDER BY (SELECT created_at FROM reader_saved x WHERE x.reader_id=$1 AND x.article_id=a.id) DESC LIMIT 200`, rd.ID)
	if err != nil {
		return err
	}
	httpx.OK(w, items)
	return nil
}

func (s *Server) readerSave(w http.ResponseWriter, r *http.Request) error {
	rd, err := s.requireReader(r)
	if err != nil {
		return err
	}
	s.DB.Exec(r.Context(), `INSERT INTO reader_saved(reader_id,article_id) SELECT $1, id FROM articles WHERE id=$2 AND status='published' ON CONFLICT DO NOTHING`, rd.ID, httpx.ParamInt(r, "id"))
	httpx.OK(w, map[string]any{"ok": true})
	return nil
}

func (s *Server) readerUnsave(w http.ResponseWriter, r *http.Request) error {
	rd, err := s.requireReader(r)
	if err != nil {
		return err
	}
	s.DB.Exec(r.Context(), `DELETE FROM reader_saved WHERE reader_id=$1 AND article_id=$2`, rd.ID, httpx.ParamInt(r, "id"))
	httpx.OK(w, map[string]any{"ok": true})
	return nil
}

// readerSavedSync merges stories saved on this device before login.
func (s *Server) readerSavedSync(w http.ResponseWriter, r *http.Request) error {
	rd, err := s.requireReader(r)
	if err != nil {
		return err
	}
	var in struct {
		IDs []int64 `json:"ids"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if len(in.IDs) > 200 {
		in.IDs = in.IDs[:200]
	}
	s.DB.Exec(r.Context(), `INSERT INTO reader_saved(reader_id,article_id) SELECT $1, id FROM articles WHERE id = ANY($2) AND status='published' ON CONFLICT DO NOTHING`, rd.ID, in.IDs)
	return s.readerMe(w, r)
}

func parseIDs(q string, max int) []int64 {
	out := []int64{}
	for _, p := range strings.Split(q, ",") {
		if n, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64); err == nil && n > 0 && len(out) < max {
			out = append(out, n)
		}
	}
	return out
}

// pubCardsByIDs returns cards in the order asked; used for device-saved stories.
func (s *Server) pubCardsByIDs(w http.ResponseWriter, r *http.Request) error {
	ids := parseIDs(r.URL.Query().Get("ids"), 100)
	m, err := s.cardsByIDs(r.Context(), ids)
	if err != nil {
		return err
	}
	out := []Card{}
	for _, id := range ids {
		if c, ok := m[id]; ok {
			out = append(out, c)
		}
	}
	httpx.OK(w, out)
	return nil
}

// pubForYou ranks recent stories by the reader's chosen sections, reading
// history and district. Without an account the device sends its own signals.
func (s *Server) pubForYou(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	q := r.URL.Query()
	secs := parseIDs(q.Get("sections"), 40)
	district, _ := strconv.Atoi(q.Get("district"))
	exclude := parseIDs(q.Get("read"), 100)
	var readerID int64
	if rd := s.reader(r); rd != nil {
		readerID = rd.ID
		for _, i := range rd.Interests {
			secs = append(secs, int64(i))
		}
		if rd.DistrictID != nil {
			district = *rd.DistrictID
		}
		rows, _ := s.DB.Query(ctx, `SELECT a.primary_section_id FROM reader_history h JOIN articles a ON a.id=h.article_id
			WHERE h.reader_id=$1 AND h.read_at>now()-interval '30 days' AND a.primary_section_id IS NOT NULL GROUP BY 1 ORDER BY count(*) DESC LIMIT 5`, rd.ID)
		for rows.Next() {
			var id int64
			rows.Scan(&id)
			secs = append(secs, id)
		}
		rows.Close()
	}
	items, err := s.cards(ctx, published+` AND a.published_at > now()-interval '7 days' AND NOT (a.id = ANY($4))
		AND NOT EXISTS (SELECT 1 FROM reader_history h WHERE h.reader_id=$3 AND h.article_id=a.id)
		ORDER BY (CASE WHEN a.primary_section_id = ANY($1) THEN 3 ELSE 0 END
		        + CASE WHEN $2>0 AND EXISTS (SELECT 1 FROM article_locations l WHERE l.article_id=a.id AND l.district_id=$2) THEN 4 ELSE 0 END
		        + least(a.view_count,5000)/2500.0
		        - extract(epoch FROM now()-a.published_at)/86400.0) DESC LIMIT 12`, secs, district, readerID, exclude)
	if err != nil {
		return err
	}
	httpx.OK(w, map[string]any{"items": items, "personalised": len(secs) > 0 || district > 0})
	return nil
}
