package auth

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"nhims/pkg/jwt"
	"nhims/pkg/notification"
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
	expiry, err := time.ParseDuration(os.Getenv("JWT_EXPIRY"))
	if err != nil {
		expiry = 24 * time.Hour
	}
	if err := saveSession(user.UserID.String(), token, expiry); err != nil {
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

// POST /api/v1/auth/logout
func (h *Handler) Logout(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		return response.Unauthorized(c)
	}
	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
	claims, err := jwt.Parse(tokenStr)
	if err != nil {
		return response.Unauthorized(c)
	}
	if err := deleteSession(claims.UserID); err != nil {
		return response.InternalError(c, err)
	}
	return response.Success(c, fiber.Map{"message": "logged out successfully"})
}

// POST /api/v1/auth/otp/send
func (h *Handler) SendOTP(c *fiber.Ctx) error {
	var req OTPSendRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if req.Phone == "" {
		return response.BadRequest(c, "phone is required")
	}

	// Check phone exists
	if !h.svc.PhoneExists(req.Phone) {
		return response.BadRequest(c, "phone number not registered")
	}

	otp := generateOTP()
	if err := saveOTP(req.Phone, otp); err != nil {
		return response.InternalError(c, err)
	}

	msg := fmt.Sprintf("Your NHIMS verification code is: %s. Valid for 5 minutes.", otp)
	if err := notification.SendSMS(req.Phone, msg); err != nil {
		return response.InternalError(c, err)
	}

	return response.Success(c, fiber.Map{"message": "OTP sent successfully"})
}

// RegisterRoutes wires all auth routes
func RegisterRoutes(api fiber.Router, db *gorm.DB) {
	h := NewHandler(db)
	auth := api.Group("/auth")
	auth.Post("/register", h.Register)
	auth.Post("/login", h.Login)
	auth.Post("/logout", h.Logout)
	auth.Post("/otp/send", h.SendOTP)
}
