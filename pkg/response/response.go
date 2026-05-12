package response

import "github.com/gofiber/fiber/v2"

func Success(c *fiber.Ctx, data interface{}) error {
	return c.Status(200).JSON(fiber.Map{"success": true, "data": data})
}

func Created(c *fiber.Ctx, data interface{}) error {
	return c.Status(201).JSON(fiber.Map{"success": true, "data": data})
}

func BadRequest(c *fiber.Ctx, msg string) error {
	return c.Status(400).JSON(fiber.Map{"success": false, "error": msg})
}

func Unauthorized(c *fiber.Ctx) error {
	return c.Status(401).JSON(fiber.Map{"success": false, "error": "unauthorized"})
}

func Forbidden(c *fiber.Ctx) error {
	return c.Status(403).JSON(fiber.Map{"success": false, "error": "forbidden"})
}

func NotFound(c *fiber.Ctx, entity string) error {
	return c.Status(404).JSON(fiber.Map{"success": false, "error": entity + " not found"})
}

func TooManyRequests(c *fiber.Ctx) error {
	return c.Status(429).JSON(fiber.Map{"success": false, "error": "too many requests — slow down"})
}

func InternalError(c *fiber.Ctx, err error) error {
	return c.Status(500).JSON(fiber.Map{"success": false, "error": err.Error()})
}
