package auth

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"nhims/pkg/jwt"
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

	user, err := h.svc.Login(req)
	if err != nil {
		return response.Unauthorized(c)
	}

	token, err := jwt.Generate(user.UserID, user.NhiID, user.Role)
	if err != nil {
		return response.InternalError(c, err)
	}

	return response.Success(c, LoginResponse{
		Token:    token,
		UserID:   user.UserID.String(),
		NhiID:    user.NhiID,
		FullName: user.FullName,
		Role:     user.Role,
	})
}

// RegisterRoutes wires auth routes
func RegisterRoutes(api fiber.Router, db *gorm.DB) {
	h := NewHandler(db)
	auth := api.Group("/auth")
	auth.Post("/register", h.Register)
	auth.Post("/login", h.Login)
}
