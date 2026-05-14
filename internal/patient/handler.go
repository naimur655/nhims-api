package patient

import (
	"strconv"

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
	// PAT-04
	patient.Get("/medical-history", h.GetMedicalHistory)
	// PAT-05
	patient.Get("/physicians/search", h.SearchPhysicians)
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

// GET /api/v1/patient/medical-history?page=1&limit=10
func (h *Handler) GetMedicalHistory(c *fiber.Ctx) error {
	nhiID, ok := c.Locals("nhi_id").(string)
	if !ok || nhiID == "" {
		return response.Unauthorized(c)
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	result, err := h.svc.GetMedicalHistory(nhiID, page, limit)
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.Success(c, result)
}

// GET /api/v1/patient/physicians/search?specialization=cardiology&division=Dhaka&page=1&limit=10
func (h *Handler) SearchPhysicians(c *fiber.Ctx) error {
	specialization := c.Query("specialization")
	division := c.Query("division")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	result, err := h.svc.SearchPhysicians(specialization, division, page, limit)
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.Success(c, result)
}
