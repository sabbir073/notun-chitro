package wpimport

import (
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sabbir073/notun-chitro/apps/api/internal/httpx"
	"github.com/sabbir073/notun-chitro/apps/api/internal/media"
)

const maxPhoto = 25 << 20

// Routes answers the WordPress plugin. Everything needs the key from import-wp -key.
func Routes(db *pgxpool.Pool, store *media.Store) func(chi.Router) {
	return func(r chi.Router) {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if !ValidKey(r.Context(), db, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")) {
					httpx.Fail(w, httpx.Err(401, "The import key is wrong or has expired."))
					return
				}
				next.ServeHTTP(w, r)
			})
		})
		r.Post("/check", httpx.H(func(w http.ResponseWriter, r *http.Request) error {
			var in struct {
				Items []Item `json:"items"`
			}
			if err := httpx.Decode(r, &in); err != nil {
				return err
			}
			need, err := Needed(r.Context(), db, in.Items)
			if err != nil {
				return err
			}
			httpx.OK(w, map[string]any{"need": need})
			return nil
		}))
		r.Post("/posts", httpx.H(func(w http.ResponseWriter, r *http.Request) error {
			var b Batch
			if err := httpx.Decode(r, &b); err != nil {
				return err
			}
			res, err := Receive(r.Context(), db, store, b)
			if err != nil {
				return err
			}
			httpx.OK(w, res)
			return nil
		}))
		r.Post("/photo", httpx.H(func(w http.ResponseWriter, r *http.Request) error {
			b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxPhoto))
			if err != nil {
				return httpx.Err(413, "photo too large or cut off")
			}
			if err := ReceivePhoto(r.Context(), db, store, r.URL.Query().Get("url"), b); err != nil {
				return httpx.Err(422, err.Error())
			}
			httpx.OK(w, map[string]bool{"ok": true})
			return nil
		}))
		r.Post("/finish", httpx.H(func(w http.ResponseWriter, r *http.Request) error {
			if err := Finish(r.Context(), db); err != nil {
				return err
			}
			httpx.OK(w, map[string]bool{"ok": true})
			return nil
		}))
	}
}
