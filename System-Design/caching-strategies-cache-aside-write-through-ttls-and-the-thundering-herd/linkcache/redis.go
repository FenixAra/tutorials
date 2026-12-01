package linkcache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// Redis is the same key layout shorty uses: shorty:link:<code>.
type Redis struct{ RDB *redis.Client }

const keyPrefix = "shorty:link:"

func (r Redis) Get(ctx context.Context, code string) (string, bool, error) {
	u, err := r.RDB.Get(ctx, keyPrefix+code).Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	}
	return u, err == nil, err
}

func (r Redis) Set(ctx context.Context, code, u string, ttl time.Duration) error {
	return r.RDB.Set(ctx, keyPrefix+code, u, ttl).Err()
}

func (r Redis) Delete(ctx context.Context, code string) error {
	return r.RDB.Del(ctx, keyPrefix+code).Err()
}
