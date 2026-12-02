// Package cache implements layer 3 of the cache design: Redis cache-aside with
// a global content version (bumped on every publish) and singleflight so a hot
// key expiring under load is rebuilt only once.
package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

const versionKey = "content:ver"

type Cache struct {
	rdb *redis.Client
	sf  singleflight.Group
}

func New(rdb *redis.Client) *Cache { return &Cache{rdb: rdb} }

func (c *Cache) Redis() *redis.Client { return c.rdb }

func (c *Cache) version(ctx context.Context) int64 {
	v, _ := c.rdb.Get(ctx, versionKey).Int64()
	return v
}

// Bump invalidates every versioned public key at once.
func (c *Cache) Bump(ctx context.Context) { c.rdb.Incr(ctx, versionKey) }

// Remember returns the cached JSON for key or builds it with fn.
func (c *Cache) Remember(ctx context.Context, key string, ttl time.Duration, fn func() (any, error)) (json.RawMessage, error) {
	full := fmt.Sprintf("pub:v%d:%s", c.version(ctx), key)
	if b, err := c.rdb.Get(ctx, full).Bytes(); err == nil {
		return b, nil
	}
	v, err, _ := c.sf.Do(full, func() (any, error) {
		data, err := fn()
		if err != nil {
			return nil, err
		}
		b, err := json.Marshal(data)
		if err != nil {
			return nil, err
		}
		c.rdb.Set(context.Background(), full, b, ttl)
		return json.RawMessage(b), nil
	})
	if err != nil {
		return nil, err
	}
	return v.(json.RawMessage), nil
}
