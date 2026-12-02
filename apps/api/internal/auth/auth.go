package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/argon2"

	"github.com/sabbir073/notun-chitro/apps/api/internal/httpx"
	"github.com/sabbir073/notun-chitro/apps/api/internal/secure"
)

const CookieName = "nc_session"

// ───────── Passwords (Argon2id) ─────────

func HashPassword(pw string) string {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	h := argon2.IDKey([]byte(pw), salt, 2, 64*1024, 2, 32)
	return fmt.Sprintf("$argon2id$v=19$m=65536,t=2,p=2$%s$%s", base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(h))
}

func CheckPassword(hash, pw string) bool {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[4])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[5])
	if err1 != nil || err2 != nil {
		return false
	}
	got := argon2.IDKey([]byte(pw), salt, 2, 64*1024, 2, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

func ValidatePassword(pw string) error {
	if len([]rune(pw)) < 10 {
		return httpx.Err(400, "পাসওয়ার্ড কমপক্ষে ১০ অক্ষরের হতে হবে")
	}
	return nil
}

// ───────── Users & sessions ─────────

type User struct {
	ID          int64    `json:"id"`
	Email       string   `json:"email"`
	Name        string   `json:"name"`
	RoleID      int      `json:"role_id"`
	RoleKey     string   `json:"role_key"`
	RoleName    string   `json:"role_name"`
	Perms       []string `json:"permissions"`
	Require2FA  bool     `json:"require_2fa"`
	TOTPEnabled bool     `json:"totp_enabled"`
	DistrictID  *int     `json:"district_id"`
	MFAPassed   bool     `json:"mfa_passed"`
	SessionID   int64    `json:"-"`
}

func (u *User) Can(p string) bool { return slices.Contains(u.Perms, p) }

// NeedsMFA is true when the role requires 2FA and this session has not passed it.
func (u *User) NeedsMFA() bool { return (u.Require2FA || u.TOTPEnabled) && !u.MFAPassed }

type Service struct {
	DB           *pgxpool.Pool
	CookieSecure bool
	CookieDomain string
}

type ctxKey struct{}

func FromCtx(ctx context.Context) *User {
	u, _ := ctx.Value(ctxKey{}).(*User)
	return u
}

const userSelect = `SELECT u.id, u.email, u.name, u.role_id, r.key, r.name, r.permissions, r.require_2fa, u.totp_enabled, u.district_id FROM staff_users u JOIN roles r ON r.id = u.role_id`

func scanUser(row pgx.Row) (*User, error) {
	u := &User{}
	err := row.Scan(&u.ID, &u.Email, &u.Name, &u.RoleID, &u.RoleKey, &u.RoleName, &u.Perms, &u.Require2FA, &u.TOTPEnabled, &u.DistrictID)
	return u, err
}

func (s *Service) GetUser(ctx context.Context, id int64) (*User, error) {
	return scanUser(s.DB.QueryRow(ctx, userSelect+` WHERE u.id=$1`, id))
}

func (s *Service) CreateSession(ctx context.Context, w http.ResponseWriter, r *http.Request, userID int64, mfaPassed bool, hours int) error {
	if hours <= 0 {
		hours = 12
	}
	token := secure.RandomToken(32)
	exp := time.Now().Add(time.Duration(hours) * time.Hour)
	_, err := s.DB.Exec(ctx, `INSERT INTO staff_sessions(token_hash,user_id,mfa_passed,ip,user_agent,expires_at) VALUES($1,$2,$3,$4,$5,$6)`,
		secure.HashToken(token), userID, mfaPassed, ClientIP(r), r.UserAgent(), exp)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: token, Path: "/", HttpOnly: true, Secure: s.CookieSecure,
		SameSite: http.SameSiteLaxMode, Expires: exp, Domain: s.CookieDomain,
	})
	return nil
}

func (s *Service) Logout(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(CookieName); err == nil {
		s.DB.Exec(ctx, `DELETE FROM staff_sessions WHERE token_hash=$1`, secure.HashToken(c.Value))
	}
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Domain: s.CookieDomain})
}

func (s *Service) userFromRequest(r *http.Request) (*User, error) {
	token := ""
	if c, err := r.Cookie(CookieName); err == nil {
		token = c.Value
	} else if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		token = strings.TrimPrefix(h, "Bearer ")
	}
	if token == "" {
		return nil, httpx.ErrUnauthorized
	}
	var sessID, uid int64
	var mfa bool
	err := s.DB.QueryRow(r.Context(), `SELECT s.id, s.user_id, s.mfa_passed FROM staff_sessions s JOIN staff_users u ON u.id=s.user_id
		WHERE s.token_hash=$1 AND s.expires_at > now() AND u.is_active`, secure.HashToken(token)).Scan(&sessID, &uid, &mfa)
	if err != nil {
		return nil, httpx.ErrUnauthorized
	}
	u, err := s.GetUser(r.Context(), uid)
	if err != nil {
		return nil, httpx.ErrUnauthorized
	}
	u.MFAPassed, u.SessionID = mfa, sessID
	return u, nil
}

// Middleware requires a logged-in user. When allowPendingMFA is false the
// session must also have passed 2FA (if the role/user requires it).
func (s *Service) Middleware(allowPendingMFA bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, err := s.userFromRequest(r)
			if err != nil {
				httpx.Fail(w, err)
				return
			}
			if !allowPendingMFA && u.NeedsMFA() {
				httpx.JSON(w, 403, map[string]any{"error": "২-ধাপ যাচাই প্রয়োজন", "mfa_required": true})
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
		})
	}
}

// Require checks a permission for the current user.
func Require(perm string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u := FromCtx(r.Context())
			if u == nil || !u.Can(perm) {
				httpx.Fail(w, httpx.ErrForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ───────── TOTP ─────────

func NewTOTP(email, issuer string) (secret, url string, err error) {
	key, err := totp.Generate(totp.GenerateOpts{Issuer: issuer, AccountName: email})
	if err != nil {
		return "", "", err
	}
	return key.Secret(), key.URL(), nil
}

func CheckTOTP(secret, code string) bool {
	return totp.Validate(strings.TrimSpace(code), secret)
}

var ErrLocked = errors.New("locked")

func ClientIP(r *http.Request) string {
	if ip := r.Header.Get("CF-Connecting-IP"); ip != "" {
		return ip
	}
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	if f := r.Header.Get("X-Forwarded-For"); f != "" {
		return strings.TrimSpace(strings.Split(f, ",")[0])
	}
	h := r.RemoteAddr
	if i := strings.LastIndex(h, ":"); i > 0 {
		return h[:i]
	}
	return h
}
