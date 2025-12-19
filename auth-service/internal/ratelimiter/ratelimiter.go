package ratelimiter

import (
	"context"
	"fmt"
	"time"

	"github.com/auth-platform/auth-service/internal/redis"
)

type RateLimiter struct {
	redis       *redis.Client
	maxAttempts int
	windowSec   int
}

func NewRateLimiter(redis *redis.Client, maxAttempts, windowSec int) *RateLimiter {
	return &RateLimiter{
		redis:       redis,
		maxAttempts: maxAttempts,
		windowSec:   windowSec,
	}
}

func (rl *RateLimiter) Allow(ctx context.Context, identifier string) (bool, error) {
	key := fmt.Sprintf("rate_limit:%s", identifier)
	
	count, err := rl.redis.Incr(ctx, key)
	if err != nil {
		return false, err
	}

	if count == 1 {
		if err := rl.redis.Expire(ctx, key, time.Duration(rl.windowSec)*time.Second); err != nil {
			return false, err
		}
	}

	return count <= int64(rl.maxAttempts), nil
}