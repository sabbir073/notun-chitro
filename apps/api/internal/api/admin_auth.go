package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/sabbir073/notun-chitro/apps/api/internal/auth"
	"github.com/sabbir073/notun-chitro/apps/api/internal/httpx"
)

func (s *Server) audit(ctx context.Context, r *http.Request, action, entity string, entityID any, data any) {
	var uid *int64
	if u := auth.FromCtx(ctx); u != nil {
		uid = &u.ID
	}
	ip := ""
	if r != nil {
		ip = auth.ClientIP(r)
	}
	s.DB.Exec(context.Background(), `INSERT INTO audit_logs(user_id,action,entity,entity_id,data,ip) VALUES($1,$2,$3,$4,$5,$6)`,
		uid, action, entity, toStr(entityID), jsonb(data), ip)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	// Per-address limit on top of the per-account lockout, so one machine cannot walk through many accounts or 2FA codes.
	if err := s.rateLimit(ctx, "stafflogin:"+auth.ClientIP(r), 20, 15*time.Minute); err != nil {
		return err
	}
	var id int64
	var hash string
	var active bool
	var failed int
	var locked *time.Time
	var totpSecret *string
	var totpOn bool
	err := s.DB.QueryRow(ctx, `SELECT id, password_hash, is_active, failed_logins, locked_until, totp_secret, totp_enabled FROM staff_users WHERE lower(email)=lower($1)`,
		strings.TrimSpace(in.Email)).Scan(&id, &hash, &active, &failed, &locked, &totpSecret, &totpOn)
	if err != nil {
		auth.CheckPassword("$argon2id$v=19$m=65536,t=2,p=2$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaGhhc2hoYXNoaGFzaA", in.Password)
		return httpx.Err(401, "ইমেইল বা পাসওয়ার্ড সঠিক নয়")
	}
	if locked != nil && locked.After(time.Now()) {
		return httpx.Err(423, "অনেকবার ভুল চেষ্টার কারণে অ্যাকাউন্ট সাময়িকভাবে লক। কিছুক্ষণ পরে চেষ্টা করুন।")
	}
	if !active || !auth.CheckPassword(hash, in.Password) {
		max := s.Settings.Int(ctx, "lockout_attempts")
		mins := s.Settings.Int(ctx, "lockout_minutes")
		if max <= 0 {
			max = 5
		}
		failed++
		if failed >= max {
			s.DB.Exec(ctx, `UPDATE staff_users SET failed_logins=0, locked_until=now()+make_interval(mins => $2) WHERE id=$1`, id, max0(mins, 15))
			s.audit(ctx, r, "auth.locked", "user", id, nil)
		} else {
			s.DB.Exec(ctx, `UPDATE staff_users SET failed_logins=$2 WHERE id=$1`, id, failed)
		}
		return httpx.Err(401, "ইমেইল বা পাসওয়ার্ড সঠিক নয়")
	}
	mfa := false
	if totpOn && totpSecret != nil && in.Code != "" {
		if !auth.CheckTOTP(*totpSecret, in.Code) {
			return httpx.Err(401, "যাচাই কোড সঠিক নয়")
		}
		mfa = true
	}
	s.DB.Exec(ctx, `UPDATE staff_users SET failed_logins=0, locked_until=NULL, last_login_at=now() WHERE id=$1`, id)
	if err := s.Auth.CreateSession(ctx, w, r, id, mfa, s.Settings.Int(ctx, "session_hours")); err != nil {
		return err
	}
	u, _ := s.Auth.GetUser(ctx, id)
	u.MFAPassed = mfa
	s.audit(ctx, r, "auth.login", "user", id, nil)
	httpx.OK(w, map[string]any{"user": u, "mfa_required": u.NeedsMFA(), "mfa_setup_required": u.Require2FA && !u.TOTPEnabled})
	return nil
}

func max0(v, def int) int {
	if v <= 0 {
		return def
	}
	return v
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) error {
	u := auth.FromCtx(r.Context())
	httpx.OK(w, map[string]any{"user": u, "mfa_required": u.NeedsMFA(), "mfa_setup_required": u.Require2FA && !u.TOTPEnabled, "permissions_catalog": auth.Permissions})
	return nil
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) error {
	s.Auth.Logout(r.Context(), w, r)
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

func (s *Server) totpSetup(w http.ResponseWriter, r *http.Request) error {
	u := auth.FromCtx(r.Context())
	if u.TOTPEnabled {
		return httpx.Err(400, "২-ধাপ যাচাই আগেই চালু আছে")
	}
	secret, url, err := auth.NewTOTP(u.Email, s.Settings.String(r.Context(), "site_name_en"))
	if err != nil {
		return err
	}
	if _, err := s.DB.Exec(r.Context(), `UPDATE staff_users SET totp_secret=$2 WHERE id=$1`, u.ID, secret); err != nil {
		return err
	}
	httpx.OK(w, map[string]string{"secret": secret, "otpauth_url": url})
	return nil
}

func (s *Server) totpVerify(w http.ResponseWriter, r *http.Request) error {
	u := auth.FromCtx(r.Context())
	var in struct {
		Code string `json:"code"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	var secret *string
	if err := s.DB.QueryRow(r.Context(), `SELECT totp_secret FROM staff_users WHERE id=$1`, u.ID).Scan(&secret); err != nil {
		return err
	}
	if secret == nil || !auth.CheckTOTP(*secret, in.Code) {
		return httpx.Err(400, "যাচাই কোড সঠিক নয়")
	}
	s.DB.Exec(r.Context(), `UPDATE staff_users SET totp_enabled=true WHERE id=$1`, u.ID)
	s.DB.Exec(r.Context(), `UPDATE staff_sessions SET mfa_passed=true WHERE id=$1`, u.SessionID)
	s.audit(r.Context(), r, "auth.2fa_verified", "user", u.ID, nil)
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) error {
	u := auth.FromCtx(r.Context())
	var in struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	var hash string
	s.DB.QueryRow(r.Context(), `SELECT password_hash FROM staff_users WHERE id=$1`, u.ID).Scan(&hash)
	if !auth.CheckPassword(hash, in.Current) {
		return httpx.Err(400, "বর্তমান পাসওয়ার্ড সঠিক নয়")
	}
	if err := auth.ValidatePassword(in.New); err != nil {
		return err
	}
	s.DB.Exec(r.Context(), `UPDATE staff_users SET password_hash=$2, updated_at=now() WHERE id=$1`, u.ID, auth.HashPassword(in.New))
	s.DB.Exec(r.Context(), `DELETE FROM staff_sessions WHERE user_id=$1 AND id<>$2`, u.ID, u.SessionID)
	s.audit(r.Context(), r, "auth.password_changed", "user", u.ID, nil)
	httpx.OK(w, map[string]bool{"ok": true})
	return nil
}
