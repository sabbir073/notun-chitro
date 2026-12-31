// Package events writes domain events to the outbox table inside the same
// transaction as the change, and relays them to NATS JetStream.
package events

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
)

const Stream = "CONTENT"

type Event struct {
	Type       string   `json:"type"` // article.published, article.updated, article.unpublished, homepage.changed, menu.changed, settings.changed, breaking.changed, section.changed, ads.changed, widgets.changed
	ArticleID  int64    `json:"article_id,omitempty"`
	Paths      []string `json:"paths,omitempty"`
	Tags       []string `json:"tags,omitempty"`
	Breaking   bool     `json:"breaking,omitempty"`
	// Push, when set, asks the worker to send a web push notification.
	Push *PushMsg `json:"push,omitempty"`
	OccurredAt time.Time `json:"occurred_at"`
}

type PushMsg struct {
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	URL   string `json:"url,omitempty"`
	By    int64  `json:"by,omitempty"`
}

// EmitTx stores an event in the outbox inside tx.
func EmitTx(ctx context.Context, tx pgx.Tx, ev Event) error {
	ev.OccurredAt = time.Now()
	b, _ := json.Marshal(ev)
	_, err := tx.Exec(ctx, `INSERT INTO outbox_events(subject, payload) VALUES($1,$2)`, "content."+ev.Type, b)
	return err
}

// EmitPool stores an event using the pool directly.
func EmitPool(ctx context.Context, db *pgxpool.Pool, ev Event) error {
	ev.OccurredAt = time.Now()
	b, _ := json.Marshal(ev)
	_, err := db.Exec(ctx, `INSERT INTO outbox_events(subject, payload) VALUES($1,$2)`, "content."+ev.Type, b)
	return err
}

func Connect(url string) (*nats.Conn, nats.JetStreamContext, error) {
	var nc *nats.Conn
	var err error
	for i := 0; i < 30; i++ {
		nc, err = nats.Connect(url, nats.Name("alokitosokal"), nats.MaxReconnects(-1))
		if err == nil {
			break
		}
		slog.Warn("waiting for nats", "err", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return nil, nil, err
	}
	js, err := nc.JetStream()
	if err != nil {
		return nil, nil, err
	}
	if _, err := js.StreamInfo(Stream); err != nil {
		_, err = js.AddStream(&nats.StreamConfig{
			Name:     Stream,
			Subjects: []string{"content.>"},
			MaxAge:   7 * 24 * time.Hour,
			Storage:  nats.FileStorage,
		})
		if err != nil {
			return nil, nil, err
		}
	}
	return nc, js, nil
}

// Relay moves pending outbox rows to JetStream. Safe to run in several
// processes: rows are claimed with SKIP LOCKED.
func Relay(ctx context.Context, db *pgxpool.Pool, js nats.JetStreamContext) {
	t := time.NewTicker(500 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		for relayBatch(ctx, db, js) > 0 {
		}
	}
}

func relayBatch(ctx context.Context, db *pgxpool.Pool, js nats.JetStreamContext) int {
	tx, err := db.Begin(ctx)
	if err != nil {
		return 0
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT id, subject, payload FROM outbox_events WHERE sent_at IS NULL ORDER BY id LIMIT 50 FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return 0
	}
	type row struct {
		id      int64
		subject string
		payload []byte
	}
	var list []row
	for rows.Next() {
		var r row
		if rows.Scan(&r.id, &r.subject, &r.payload) == nil {
			list = append(list, r)
		}
	}
	rows.Close()
	sent := 0
	for _, r := range list {
		if _, err := js.Publish(r.subject, r.payload, nats.MsgId("outbox-"+itoa(r.id))); err != nil {
			slog.Warn("outbox publish failed", "id", r.id, "err", err)
			tx.Exec(ctx, `UPDATE outbox_events SET attempts=attempts+1 WHERE id=$1`, r.id)
			continue
		}
		tx.Exec(ctx, `UPDATE outbox_events SET sent_at=now() WHERE id=$1`, r.id)
		sent++
	}
	tx.Commit(ctx)
	return sent
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
