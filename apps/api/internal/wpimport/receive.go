package wpimport

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sabbir073/notun-chitro/apps/api/internal/events"
	"github.com/sabbir073/notun-chitro/apps/api/internal/media"
)

// The other way round: a plugin in the old WordPress sends the stories here
// (deploy/wordpress-plugin). Same rules as the import that reads the old site.

type missingPhoto string

func (m missingPhoto) Error() string { return "photo not received yet: " + string(m) }

type missingPhotos []string

func (m missingPhotos) Error() string { return fmt.Sprintf("%d photos not received yet", len(m)) }

func hashKey(k string) string {
	h := sha256.Sum256([]byte(k))
	return hex.EncodeToString(h[:])
}

// NewKey cancels the old key and, if create is set, makes one that works for 14 days.
func NewKey(ctx context.Context, db *pgxpool.Pool, create bool) (string, error) {
	if _, err := db.Exec(ctx, `DELETE FROM import_keys`); err != nil {
		return "", err
	}
	if !create {
		return "cancelled", nil
	}
	b := make([]byte, 24)
	rand.Read(b)
	k := hex.EncodeToString(b)
	_, err := db.Exec(ctx, `INSERT INTO import_keys(key_hash, expires_at) VALUES($1, now() + interval '14 days')`, hashKey(k))
	return k, err
}

func ValidKey(ctx context.Context, db *pgxpool.Pool, k string) bool {
	var ok bool
	err := db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM import_keys WHERE key_hash=$1 AND expires_at > now())`, hashKey(k)).Scan(&ok)
	return err == nil && ok
}

// Item is one story on the old site and when it was last changed there.
type Item struct {
	ID       int64  `json:"id"`
	Modified string `json:"modified"`
}

// Needed returns the stories that are not here yet, have changed, or miss a photo.
func Needed(ctx context.Context, db *pgxpool.Pool, items []Item) ([]int64, error) {
	ids := make([]int64, len(items))
	for i, it := range items {
		ids[i] = it.ID
	}
	have, err := loadStates(ctx, db, ids)
	if err != nil {
		return nil, err
	}
	need := []int64{}
	for _, it := range items {
		if have.needs(it.ID, wpTime(it.Modified)) {
			need = append(need, it.ID)
		}
	}
	return need, nil
}

type Batch struct {
	Site        string         `json:"site"`
	Categories  map[int]string `json:"categories"`
	Posts       []post         `json:"posts"`
	Media       []wpMedia      `json:"media"`
	Unavailable []string       `json:"unavailable"` // photos asked for before that WordPress does not have
}

type Result struct {
	Saved      []int64          `json:"saved"`
	Incomplete []int64          `json:"incomplete"` // saved, but a photo is gone from the old site
	Missing    []string         `json:"missing"`    // send these photos, then the unsaved stories again
	Failed     map[int64]string `json:"failed"`
}

func siteURL(s string) (string, error) {
	u, err := url.Parse(strings.TrimRight(s, "/"))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", errors.New("invalid site address")
	}
	return u.String(), nil
}

// Receive saves the stories whose photos are all here and lists the photos still needed.
func Receive(ctx context.Context, db *pgxpool.Pool, store *media.Store, b Batch) (*Result, error) {
	site, err := siteURL(b.Site)
	if err != nil {
		return nil, err
	}
	im := &Importer{Site: site, DB: db, Media: store, unavailable: map[string]bool{}}
	for _, u := range b.Unavailable {
		im.unavailable[u] = true
	}
	if err := im.loadSections(ctx); err != nil {
		return nil, err
	}
	pics := map[int64]wpMedia{}
	for _, m := range b.Media {
		pics[m.ID] = m
	}
	rank := rankCategories(b.Categories)
	res := &Result{Saved: []int64{}, Incomplete: []int64{}, Missing: []string{}, Failed: map[int64]string{}}
	asked := map[string]bool{}
	for _, p := range b.Posts {
		complete, err := im.save(ctx, p, pics, rank)
		var missing missingPhotos
		switch {
		case errors.As(err, &missing):
			for _, u := range missing {
				if !asked[u] {
					asked[u] = true
					res.Missing = append(res.Missing, u)
				}
			}
		case err != nil:
			res.Failed[p.ID] = err.Error()
		default:
			res.Saved = append(res.Saved, p.ID)
			if !complete {
				res.Incomplete = append(res.Incomplete, p.ID)
			}
		}
	}
	return res, nil
}

// ReceivePhoto stores a photo that Receive asked for.
func ReceivePhoto(ctx context.Context, db *pgxpool.Pool, store *media.Store, addr string, b []byte) error {
	u, err := url.Parse(addr)
	if err != nil || !strings.HasPrefix(u.Path, "/wp-content/") {
		return errors.New("invalid photo address")
	}
	exists := func() (ok bool) {
		db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM legacy_media WHERE url=$1)`, addr).Scan(&ok)
		return ok
	}
	if exists() {
		return nil
	}
	_, err = (&Importer{DB: db, Media: store}).storePicture(ctx, addr, "", "", b)
	if err != nil && exists() { // another request stored it at the same moment
		return nil
	}
	return err
}

// Finish clears every cache layer so the new stories show.
func Finish(ctx context.Context, db *pgxpool.Pool) error {
	return events.EmitPool(ctx, db, events.Event{Type: "section.changed", Paths: []string{"/", "/latest"}})
}
