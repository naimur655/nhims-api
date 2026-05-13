package auth

import (
	"fmt"
	"nhims/internal/middleware"
	"nhims/pkg/audit"
	"nhims/pkg/jwt"
	"nhims/pkg/notification"
	"nhims/pkg/response"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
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

	// Log registration
	audit.Log(h.svc.db, res.UserID, "PATIENT_REGISTERED", "users",
		res.UserID, "", res.NhiID,
		c.IP(), c.Get("User-Agent"))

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
		// Log failed login
		audit.Log(h.svc.db, "", "LOGIN_FAILED", "users", "",
			"", req.Phone,
			c.IP(), c.Get("User-Agent"))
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

	// Log successful login
	audit.Log(h.svc.db, user.UserID.String(), "LOGIN_SUCCESS", "users",
		user.UserID.String(), "", user.Role,
		c.IP(), c.Get("User-Agent"))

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

// POST /api/v1/auth/otp/verify
func (h *Handler) VerifyOTP(c *fiber.Ctx) error {
	var req OTPVerifyRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if req.Phone == "" || req.OTP == "" {
		return response.BadRequest(c, "phone and otp are required")
	}
	if !verifyOTP(req.Phone, req.OTP) {
		return response.BadRequest(c, "invalid or expired OTP")
	}
	_ = deleteOTP(req.Phone)
	resetToken, err := generateResetToken()
	if err != nil {
		return response.InternalError(c, err)
	}
	if err := saveResetToken(resetToken, req.Phone); err != nil {
		return response.InternalError(c, err)
	}
	return response.Success(c, OTPVerifyResponse{
		ResetToken: resetToken,
		Message:    "OTP verified — use reset_token to reset your password",
	})
}

// POST /api/v1/auth/password/reset
func (h *Handler) ResetPassword(c *fiber.Ctx) error {
	var req PasswordResetRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if req.ResetToken == "" || req.NewPassword == "" {
		return response.BadRequest(c, "reset_token and new_password are required")
	}
	if len(req.NewPassword) < 8 {
		return response.BadRequest(c, "password must be at least 8 characters")
	}
	phone, err := getPhoneFromResetToken(req.ResetToken)
	if err != nil {
		return response.BadRequest(c, "invalid or expired reset token")
	}
	if err := h.svc.ResetPassword(phone, req.NewPassword); err != nil {
		return response.InternalError(c, err)
	}
	_ = deleteResetToken(req.ResetToken)
	return response.Success(c, fiber.Map{"message": "password reset successfully — please login"})
}

// POST /api/v1/auth/nhi/retrieve
func (h *Handler) RetrieveNHI(c *fiber.Ctx) error {
	var req NHIRetrieveRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if req.ResetToken == "" {
		return response.BadRequest(c, "reset_token is required")
	}
	phone, err := getPhoneFromResetToken(req.ResetToken)
	if err != nil {
		return response.BadRequest(c, "invalid or expired reset token")
	}
	nhiID, fullName, err := h.svc.GetNHIByPhone(phone)
	if err != nil {
		return response.InternalError(c, err)
	}
	_ = deleteResetToken(req.ResetToken)
	return response.Success(c, NHIRetrieveResponse{
		NhiID:    nhiID,
		FullName: fullName,
		Message:  "NHI-ID retrieved successfully",
	})
}

// PUT /api/v1/auth/password  (requires Protected middleware)
// PUT /api/v1/auth/password  (requires Protected middleware)
func (h *Handler) ChangePassword(c *fiber.Ctx) error {
	var req PasswordChangeRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if req.CurrentPassword == "" || req.NewPassword == "" {
		return response.BadRequest(c, "current_password and new_password are required")
	}
	if len(req.NewPassword) < 8 {
		return response.BadRequest(c, "new password must be at least 8 characters")
	}
	nhiID, ok := c.Locals("nhi_id").(string)
	if !ok || nhiID == "" {
		return response.Unauthorized(c)
	}
	if err := h.svc.ChangePassword(nhiID, req.CurrentPassword, req.NewPassword); err != nil {
		return response.BadRequest(c, err.Error())
	}
	userID, _ := c.Locals("user_id").(string)
	_ = deleteSession(userID)
	audit.Log(h.svc.db, userID, "PASSWORD_CHANGED", "users",
		"", "", nhiID,
		c.IP(), c.Get("User-Agent"))
	return response.Success(c, fiber.Map{"message": "password changed successfully — please log in again"})
}

// RegisterRoutes wires all auth routes
func RegisterRoutes(api fiber.Router, db *gorm.DB) {
	h := NewHandler(db)
	auth := api.Group("/auth")
	auth.Post("/register", h.Register)
	auth.Post("/login", h.Login)
	auth.Post("/logout", h.Logout)
	auth.Post("/otp/send", h.SendOTP)
	auth.Post("/otp/verify", h.VerifyOTP)
	auth.Post("/password/reset", h.ResetPassword)
	auth.Post("/nhi/retrieve", h.RetrieveNHI)
	auth.Put("/password", middleware.Protected(), h.ChangePassword)
	auth.Get("/me", middleware.Protected(), h.GetProfile)

	// ── MFA routes ──────────────────────────────────────────
	auth.Post("/refresh", middleware.Protected(), h.RefreshToken)
	auth.Post("/mfa/setup", middleware.Protected(), h.SetupMFA)
	auth.Post("/mfa/verify", middleware.Protected(), h.VerifyMFA)
	auth.Delete("/mfa/disable", middleware.Protected(), h.DisableMFA)
}

// POST /api/v1/auth/mfa/setup
func (h *Handler) SetupMFA(c *fiber.Ctx) error {
	nhiID, ok := c.Locals("nhi_id").(string)
	if !ok || nhiID == "" {
		return response.Unauthorized(c)
	}
	res, err := h.svc.SetupMFA(nhiID)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}
	audit.Log(h.svc.db, "", "MFA_SETUP_INITIATED", "users",
		"", "", nhiID,
		c.IP(), c.Get("User-Agent"))
	return response.Success(c, res)
}

// POST /api/v1/auth/mfa/verify
func (h *Handler) VerifyMFA(c *fiber.Ctx) error {
	nhiID, ok := c.Locals("nhi_id").(string)
	if !ok || nhiID == "" {
		return response.Unauthorized(c)
	}
	var req MFAVerifyRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if req.Code == "" {
		return response.BadRequest(c, "code is required")
	}
	if err := h.svc.VerifyAndEnableMFA(nhiID, req.Code); err != nil {
		return response.BadRequest(c, err.Error())
	}
	audit.Log(h.svc.db, "", "MFA_ENABLED", "users",
		"", "", nhiID,
		c.IP(), c.Get("User-Agent"))
	return response.Success(c, fiber.Map{"message": "MFA enabled successfully"})
}

// DELETE /api/v1/auth/mfa/disable
func (h *Handler) DisableMFA(c *fiber.Ctx) error {
	nhiID, ok := c.Locals("nhi_id").(string)
	if !ok || nhiID == "" {
		return response.Unauthorized(c)
	}
	var req MFAVerifyRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if req.Code == "" {
		return response.BadRequest(c, "code is required")
	}
	if err := h.svc.DisableMFA(nhiID, req.Code); err != nil {
		return response.BadRequest(c, err.Error())
	}
	audit.Log(h.svc.db, "", "MFA_DISABLED", "users",
		"", "", nhiID,
		c.IP(), c.Get("User-Agent"))
	return response.Success(c, fiber.Map{"message": "MFA disabled successfully"})
}

// GET /api/v1/auth/me
func (h *Handler) GetProfile(c *fiber.Ctx) error {
	nhiID, ok := c.Locals("nhi_id").(string)
	if !ok || nhiID == "" {
		return response.Unauthorized(c)
	}

	profile, err := h.svc.GetProfile(nhiID)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	audit.Log(h.svc.db, "", "PROFILE_VIEWED", "users",
		"", "", nhiID,
		c.IP(), c.Get("User-Agent"))

	return response.Success(c, profile)
}

// POST /api/v1/auth/refresh
func (h *Handler) RefreshToken(c *fiber.Ctx) error {
	nhiID, ok := c.Locals("nhi_id").(string)
	if !ok || nhiID == "" {
		return response.Unauthorized(c)
	}
	role, _ := c.Locals("role").(string)
	userID, _ := c.Locals("user_id").(string)

	token, err := h.svc.RefreshToken(nhiID, role)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	expiry, err := time.ParseDuration(os.Getenv("JWT_EXPIRY"))
	if err != nil {
		expiry = 24 * time.Hour
	}
	_ = deleteSession(userID)
	if err := saveSession(userID, token, expiry); err != nil {
		return response.InternalError(c, err)
	}

	audit.Log(h.svc.db, userID, "TOKEN_REFRESHED", "users",
		"", "", nhiID,
		c.IP(), c.Get("User-Agent"))

	return response.Success(c, RefreshResponse{
		Token:   token,
		Message: "token refreshed successfully",
	})
}
