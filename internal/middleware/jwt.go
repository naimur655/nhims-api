package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"nhims/pkg/jwt"
	"nhims/pkg/response"
)

// Protected validates the Bearer JWT and injects claims into locals.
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

		c.Locals("user_id", claims.UserID)
		c.Locals("nhi_id", claims.NhiID)
		c.Locals("role", claims.Role)

		return c.Next()
	}
}

// RequireRole allows only the specified roles through.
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
