// Package push delivers web push notifications to subscribed browsers.
package push

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sabbir073/notun-chitro/apps/api/internal/settings"
)

type Message struct {
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	URL   string `json:"url,omitempty"`
	Image string `json:"image,omitempty"`
	Tag   string `json:"tag,omitempty"`
	By    int64  `json:"-"`
}

var ErrDisabled = errors.New("ওয়েব পুশ চালু নেই বা VAPID কী দেওয়া হয়নি")

func GenerateKeys() (private, public string, err error) { return webpush.GenerateVAPIDKeys() }

// Send delivers msg to every subscription and removes the ones browsers have dropped.
func Send(ctx context.Context, db *pgxpool.Pool, st *settings.Service, msg Message) (sent, failed int, err error) {
	pub, priv := st.String(ctx, "vapid_public_key"), st.String(ctx, "vapid_private_key")
	if !st.Bool(ctx, "push_enabled") || pub == "" || priv == "" {
		return 0, 0, ErrDisabled
	}
	subject := strings.TrimPrefix(st.String(ctx, "vapid_subject"), "mailto:")
	payload, _ := json.Marshal(msg)
	rows, err := db.Query(ctx, `SELECT id, endpoint, p256dh, auth FROM push_subscriptions ORDER BY id`)
	if err != nil {
		return 0, 0, err
	}
	type sub struct {
		id                   int64
		endpoint, p256, auth string
	}
	subs := []sub{}
	for rows.Next() {
		var s sub
		rows.Scan(&s.id, &s.endpoint, &s.p256, &s.auth)
		subs = append(subs, s)
	}
	rows.Close()
	var ok, bad int64
	sem := make(chan struct{}, 20)
	var wg sync.WaitGroup
	for _, s := range subs {
		wg.Add(1)
		sem <- struct{}{}
		go func(s sub) {
			defer func() { <-sem; wg.Done() }()
			resp, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{Endpoint: s.endpoint, Keys: webpush.Keys{P256dh: s.p256, Auth: s.auth}},
				&webpush.Options{Subscriber: subject, VAPIDPublicKey: pub, VAPIDPrivateKey: priv, TTL: 3600, Urgency: webpush.UrgencyHigh})
			if err != nil {
				atomic.AddInt64(&bad, 1)
				return
			}
			resp.Body.Close()
			switch {
			case resp.StatusCode == 404 || resp.StatusCode == 410:
				db.Exec(ctx, `DELETE FROM push_subscriptions WHERE id=$1`, s.id)
				atomic.AddInt64(&bad, 1)
			case resp.StatusCode >= 300:
				atomic.AddInt64(&bad, 1)
			default:
				db.Exec(ctx, `UPDATE push_subscriptions SET last_ok_at=now() WHERE id=$1`, s.id)
				atomic.AddInt64(&ok, 1)
			}
		}(s)
	}
	wg.Wait()
	var by *int64
	if msg.By > 0 {
		by = &msg.By
	}
	db.Exec(ctx, `INSERT INTO push_log(title,url,sent,failed,created_by) VALUES($1,$2,$3,$4,$5)`, msg.Title, msg.URL, ok, bad, by)
	slog.Info("web push sent", "title", msg.Title, "sent", ok, "failed", bad)
	return int(ok), int(bad), nil
}
