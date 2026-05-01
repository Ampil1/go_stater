package middleware

import (
	"context"
	"fmt"
	"go-starter/internal/config"
	"go-starter/pkg/utils"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func RateLimit(rdb *redis.Client, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// key by IP address
		key := fmt.Sprintf("ratelimit:%s", c.ClientIP())

		ctx := context.Background()

		// increment counter
		count, err := rdb.Incr(ctx, key).Result()
		if err != nil {
			// Redis down? allow request (fail open)
			c.Next()
			return
		}

		// set expiry on first request
		if count == 1 {
			rdb.Expire(ctx, key,
				time.Duration(cfg.RateLimitDuration)*time.Second,
			)
		}

		// check limit
		if count > int64(cfg.RateLimitRequests) {
			utils.TooManyRequests(c)
			c.Abort()
			return
		}

		// add headers so client knows limit
		c.Header("X-RateLimit-Limit",
			fmt.Sprintf("%d", cfg.RateLimitRequests))
		c.Header("X-RateLimit-Remaining",
			fmt.Sprintf("%d", cfg.RateLimitRequests-int(count)))

		c.Next()
	}
}
