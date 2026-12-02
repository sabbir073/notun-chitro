package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/sabbir073/notun-chitro/apps/api/internal/secure"
)

const verKey = "settings:ver"

type Service struct {
	db  *pgxpool.Pool
	rdb *redis.Client
	box *secure.Box

	mu       sync.RWMutex
	values   map[string]any // decrypted
	loadedAt time.Time
	ver      int64
}

func New(db *pgxpool.Pool, rdb *redis.Client, box *secure.Box) *Service {
	return &Service{db: db, rdb: rdb, box: box}
}

type stored struct {
	V   any    `json:"v,omitempty"`
	Enc string `json:"enc,omitempty"`
}

func (s *Service) load(ctx context.Context) error {
	rows, err := s.db.Query(ctx, `SELECT key, value FROM settings`)
	if err != nil {
		return err
	}
	defer rows.Close()
	vals := map[string]any{}
	for _, g := range Schema {
		for _, f := range g.Fields {
			if f.Default != nil {
				vals[f.Key] = f.Default
			} else if f.Type == TBool {
				vals[f.Key] = false
			} else {
				vals[f.Key] = ""
			}
		}
	}
	for rows.Next() {
		var k string
		var raw []byte
		if err := rows.Scan(&k, &raw); err != nil {
			return err
		}
		var st stored
		if json.Unmarshal(raw, &st) != nil {
			continue
		}
		if st.Enc != "" {
			if plain, err := s.box.Decrypt(st.Enc); err == nil {
				vals[k] = plain
			}
			continue
		}
		vals[k] = st.V
	}
	ver, _ := s.rdb.Get(ctx, verKey).Int64()
	s.mu.Lock()
	s.values, s.loadedAt, s.ver = vals, time.Now(), ver
	s.mu.Unlock()
	return nil
}

func (s *Service) ensure(ctx context.Context) map[string]any {
	s.mu.RLock()
	vals, at, ver := s.values, s.loadedAt, s.ver
	s.mu.RUnlock()
	if vals != nil && time.Since(at) < 3*time.Second {
		return vals
	}
	if vals != nil {
		cur, err := s.rdb.Get(ctx, verKey).Int64()
		if err == nil && cur == ver && time.Since(at) < 5*time.Minute {
			s.mu.Lock()
			s.loadedAt = time.Now()
			s.mu.Unlock()
			return vals
		}
	}
	if err := s.load(ctx); err != nil && vals != nil {
		return vals
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.values
}

// Refresh drops the short-lived local copy so the next read sees a change
// another process (the CMS) has just saved.
func (s *Service) Refresh() {
	s.mu.Lock()
	s.loadedAt = time.Time{}
	s.ver = -1
	s.mu.Unlock()
}

// All returns every setting with secrets decrypted (internal use only).
func (s *Service) All(ctx context.Context) map[string]any { return s.ensure(ctx) }

func (s *Service) String(ctx context.Context, key string) string {
	v := s.ensure(ctx)[key]
	switch t := v.(type) {
	case string:
		return t
	case nil:
		return ""
	default:
		return fmt.Sprint(t)
	}
}

func (s *Service) Bool(ctx context.Context, key string) bool {
	switch t := s.ensure(ctx)[key].(type) {
	case bool:
		return t
	case string:
		b, _ := strconv.ParseBool(t)
		return b
	}
	return false
}

func (s *Service) Int(ctx context.Context, key string) int {
	switch t := s.ensure(ctx)[key].(type) {
	case float64:
		return int(t)
	case int:
		return t
	case string:
		i, _ := strconv.Atoi(strings.TrimSpace(t))
		return i
	}
	return 0
}

// Public returns only fields flagged Public (for the reader site).
func (s *Service) Public(ctx context.Context) map[string]any {
	all := s.ensure(ctx)
	out := map[string]any{}
	for _, g := range Schema {
		for _, f := range g.Fields {
			if f.Public && f.Type != TSecret {
				out[f.Key] = all[f.Key]
			}
		}
	}
	return out
}

// AdminView returns all values with secrets masked.
func (s *Service) AdminView(ctx context.Context) map[string]any {
	all := s.ensure(ctx)
	out := map[string]any{}
	for _, g := range Schema {
		for _, f := range g.Fields {
			v := all[f.Key]
			if f.Type == TSecret {
				str, _ := v.(string)
				out[f.Key] = Mask(str)
				continue
			}
			out[f.Key] = v
		}
	}
	return out
}

func Mask(s string) string {
	if s == "" {
		return ""
	}
	if len(s) <= 8 {
		return "••••••"
	}
	return "••••••" + s[len(s)-4:]
}

// Update saves the given values. Secret fields are only replaced when a new,
// non-masked value is sent; sending "" for a secret clears it only when
// clear_<key> is true.
func (s *Service) Update(ctx context.Context, in map[string]any, userID int64) ([]string, error) {
	changed := []string{}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	for k, v := range in {
		f, ok := Lookup(k)
		if !ok {
			continue
		}
		var st stored
		if f.Type == TSecret {
			str, _ := v.(string)
			str = strings.TrimSpace(str)
			if strings.HasPrefix(str, "••••") {
				continue // unchanged mask
			}
			if str == "" {
				if clear, _ := in["clear_"+k].(bool); !clear {
					continue
				}
			} else {
				enc, err := s.box.Encrypt(str)
				if err != nil {
					return nil, err
				}
				st.Enc = enc
			}
		} else {
			nv, err := coerce(f, v)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", f.Label, err)
			}
			st.V = nv
		}
		raw, _ := json.Marshal(st)
		if _, err := tx.Exec(ctx, `INSERT INTO settings(key,value,updated_at,updated_by) VALUES($1,$2,now(),$3)
			ON CONFLICT (key) DO UPDATE SET value=EXCLUDED.value, updated_at=now(), updated_by=EXCLUDED.updated_by`, k, raw, userID); err != nil {
			return nil, err
		}
		changed = append(changed, k)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	s.rdb.Incr(ctx, verKey)
	_ = s.load(ctx)
	return changed, nil
}

func coerce(f Field, v any) (any, error) {
	switch f.Type {
	case TBool:
		switch t := v.(type) {
		case bool:
			return t, nil
		case string:
			return t == "true" || t == "1" || t == "on", nil
		}
		return false, nil
	case TNumber, TMedia:
		switch t := v.(type) {
		case float64:
			return t, nil
		case string:
			if strings.TrimSpace(t) == "" {
				return nil, nil
			}
			n, err := strconv.ParseFloat(strings.TrimSpace(t), 64)
			if err != nil {
				return nil, fmt.Errorf("সংখ্যা দিন")
			}
			return n, nil
		case nil:
			return nil, nil
		}
		return nil, fmt.Errorf("সংখ্যা দিন")
	case TSelect:
		str := fmt.Sprint(v)
		for _, o := range f.Options {
			if o.Value == str {
				return str, nil
			}
		}
		return nil, fmt.Errorf("অবৈধ বিকল্প")
	case TColor:
		str := strings.TrimSpace(fmt.Sprint(v))
		if !strings.HasPrefix(str, "#") || (len(str) != 7 && len(str) != 4) {
			return nil, fmt.Errorf("রং #RRGGBB আকারে দিন")
		}
		return str, nil
	default:
		if v == nil {
			return "", nil
		}
		return fmt.Sprint(v), nil
	}
}
