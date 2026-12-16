package sources

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	rdb *redis.Client
}

func NewCache(rdb *redis.Client) *Cache {
	return &Cache{rdb: rdb}
}

func (c *Cache) SetStatus(ctx context.Context, sourceID, status string) error {
	if c.rdb == nil {
		return nil
	}
	payload, _ := json.Marshal(map[string]string{"source_id": sourceID, "status": status})
	return c.rdb.Set(ctx, "source:status:"+sourceID, payload, 24*time.Hour).Err()
}
