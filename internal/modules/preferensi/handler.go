package preferensi

import (
	"github.com/Araryarch67/Kapro-backend/internal/middleware"
	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Handler struct{ Service *Service }

// Mine: GET /api/v1/kelompok-saya/preferensi (mahasiswa)
func (h *Handler) Mine(c *fiber.Ctx) error {
	rows, err := h.Service.Mine(c.UserContext(), middleware.CurrentUser(c))
	if err != nil {
		return err
	}
	return response.OK(c, "Preferensi kelompok", rows)
}

// Replace: PUT /api/v1/kelompok-saya/preferensi (mahasiswa)
func (h *Handler) Replace(c *fiber.Ctx) error {
	var req PreferensiRequest
	if err := response.ParseBody(c, &req); err != nil {
		return err
	}
	if errs := req.Validate(); errs != nil {
		return response.Validation("Preferensi tidak valid", errs)
	}
	rows, err := h.Service.Replace(c.UserContext(), middleware.CurrentUser(c), req.KodeProyek)
	if err != nil {
		return err
	}
	return response.OK(c, "Preferensi disimpan", rows)
}

// Summary: GET /api/v1/rekap/preferensi (koordinator)
func (h *Handler) Summary(c *fiber.Ctx) error {
	rows, err := h.Service.Summary(c.UserContext())
	if err != nil {
		return err
	}
	return response.OK(c, "Rekap preferensi kelompok", rows)
}

// Register memasang rute modul preferensi.
func Register(r fiber.Router, db *gorm.DB) {
	h := &Handler{Service: &Service{DB: db}}
	mahasiswa := middleware.RequireRole(models.RoleMahasiswa)
	r.Get("/kelompok-saya/preferensi", mahasiswa, h.Mine)
	r.Put("/kelompok-saya/preferensi", mahasiswa, h.Replace)
	r.Get("/rekap/preferensi", middleware.RequireRole(models.RoleKoordinator), h.Summary)
}
