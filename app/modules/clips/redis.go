package clips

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

func (c *Cache) SetRenderStatus(ctx context.Context, clipID, status string) error {
	if c.rdb == nil {
		return nil
	}
	payload, _ := json.Marshal(map[string]string{"clip_id": clipID, "status": status})
	return c.rdb.Set(ctx, "clip:status:"+clipID, payload, 24*time.Hour).Err()
}
