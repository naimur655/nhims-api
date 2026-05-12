package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"nhims/pkg/redisstore"
	"nhims/pkg/response"
)

func RateLimit(maxRequests int, window time.Duration) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ip := c.IP()
		key := fmt.Sprintf("ratelimit:%s", ip)
		ctx := context.Background()

		count, err := redisstore.Client.Incr(ctx, key).Result()
		if err != nil {
			return c.Next()
		}

		if count == 1 {
			redisstore.Client.Expire(ctx, key, window)
		}

		if count > int64(maxRequests) {
			return response.TooManyRequests(c)
		}

		return c.Next()
	}
}
