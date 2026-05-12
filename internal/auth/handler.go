package auth

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"nhims/pkg/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(db *gorm.DB) *Handler {
	return &Handler{svc: NewService(db)}
}

// POST /api/v1/auth/register
func (h *Handler) Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	res, err := h.svc.RegisterPatient(req)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}
	return response.Created(c, res)
}

// POST /api/v1/auth/login
func (h *Handler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	_, err := h.svc.Login(req)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	// JWT will be added in AUTH-02
	return response.Success(c, fiber.Map{"message": "login successful — JWT coming in AUTH-02"})
}

// RegisterRoutes wires auth routes
func RegisterRoutes(api fiber.Router, db *gorm.DB) {
	h := NewHandler(db)
	auth := api.Group("/auth")
	auth.Post("/register", h.Register)
	auth.Post("/login",    h.Login)
}
