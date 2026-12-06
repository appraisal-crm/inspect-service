package dedup

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

const keyPrefix = "inspect:dedup:"

type Deduplicator struct {
	rdb *redis.Client
	ttl time.Duration
}

func New(rdb *redis.Client, ttl time.Duration) *Deduplicator {
	return &Deduplicator{rdb: rdb, ttl: ttl}
}

// Seen reads the completion marker. The marker is written only after processing.
func (d *Deduplicator) Seen(ctx context.Context, eventID string) (bool, error) {
	n, err := d.rdb.Exists(ctx, keyPrefix+eventID).Result()
	return n != 0, err
}

func (d *Deduplicator) Mark(ctx context.Context, eventID string) error {
	return d.rdb.Set(ctx, keyPrefix+eventID, 1, d.ttl).Err()
}
