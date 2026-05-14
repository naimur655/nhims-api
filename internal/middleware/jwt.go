package middleware

import (
	"context"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
	"nhims/pkg/jwt"
	"nhims/pkg/redisstore"
	"nhims/pkg/response"
)

func Protected() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return response.Unauthorized(c)
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := jwt.Parse(tokenStr)
		if err != nil {
			return response.Unauthorized(c)
		}

		// Validate session exists in Redis (keyed by nhi_id — stable, no UUID byte-order issues)
		key := fmt.Sprintf("session:%s", claims.NhiID)
		stored, err := redisstore.Client.Get(context.Background(), key).Result()
		if err != nil || stored != tokenStr {
			return response.Unauthorized(c)
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("nhi_id", claims.NhiID)
		c.Locals("role", claims.Role)

		return c.Next()
	}
}

func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		role, ok := c.Locals("role").(string)
		if !ok {
			return response.Unauthorized(c)
		}
		for _, r := range roles {
			if role == r {
				return c.Next()
			}
		}
		return response.Forbidden(c)
	}
}
