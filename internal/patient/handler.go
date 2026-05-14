package patient

import (
	"nhims/internal/middleware"
	"nhims/pkg/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Handler struct {
	svc *Service
}

func NewHandler(db *gorm.DB) *Handler {
	return &Handler{svc: NewService(db)}
}

// RegisterRoutes wires all patient routes under /api/v1/patient
func RegisterRoutes(api fiber.Router, db *gorm.DB) {
	h := NewHandler(db)
	patient := api.Group("/patient", middleware.Protected())

	// PAT-02
	patient.Get("/profile", h.GetProfile)
	// PAT-03
	patient.Put("/profile", h.UpdateProfile)
}

// GET /api/v1/patient/profile
func (h *Handler) GetProfile(c *fiber.Ctx) error {
	nhiID, ok := c.Locals("nhi_id").(string)
	if !ok || nhiID == "" {
		return response.Unauthorized(c)
	}

	profile, err := h.svc.GetProfile(nhiID)
	if err != nil {
		return response.NotFound(c, "patient profile")
	}

	return response.Success(c, profile)
}

// PUT /api/v1/patient/profile
func (h *Handler) UpdateProfile(c *fiber.Ctx) error {
	nhiID, ok := c.Locals("nhi_id").(string)
	if !ok || nhiID == "" {
		return response.Unauthorized(c)
	}

	var req UpdateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	if err := h.svc.UpdateProfile(nhiID, req); err != nil {
		return response.InternalError(c, err)
	}

	// Return the updated profile
	profile, err := h.svc.GetProfile(nhiID)
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.Success(c, profile)
}
