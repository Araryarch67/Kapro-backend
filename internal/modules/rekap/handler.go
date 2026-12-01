package rekap

import (
	"github.com/Araryarch67/Kapro-backend/internal/middleware"
	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Handler struct{ Service *Service }

// UnassignedGroups: GET /api/v1/rekap/kelompok-belum-ditugaskan
func (h *Handler) UnassignedGroups(c *fiber.Ctx) error {
	rows, err := h.Service.UnassignedGroups(c.UserContext())
	if err != nil {
		return err
	}
	return response.OK(c, "Kelompok yang belum ditugaskan", rows)
}

// ProjectsWithQuota: GET /api/v1/rekap/proyek-bersisa
func (h *Handler) ProjectsWithQuota(c *fiber.Ctx) error {
	rows, err := h.Service.ProjectsWithQuota(c.UserContext())
	if err != nil {
		return err
	}
	return response.OK(c, "Proyek dengan sisa kuota", rows)
}

// ExportCSV: GET /api/v1/ekspor/penugasan.csv (text/csv)
func (h *Handler) ExportCSV(c *fiber.Ctx) error {
	data, err := h.Service.ExportCSV(c.UserContext())
	if err != nil {
		return err
	}
	c.Set(fiber.HeaderContentType, "text/csv; charset=utf-8")
	c.Set(fiber.HeaderContentDisposition, `attachment; filename="penugasan.csv"`)
	return c.Send(data)
}

// Register memasang rute modul rekap (koordinator saja).
func Register(r fiber.Router, db *gorm.DB) {
	h := &Handler{Service: &Service{DB: db}}
	koordinator := middleware.RequireRole(models.RoleKoordinator)
	r.Get("/rekap/kelompok-belum-ditugaskan", koordinator, h.UnassignedGroups)
	r.Get("/rekap/proyek-bersisa", koordinator, h.ProjectsWithQuota)
	r.Get("/ekspor/penugasan.csv", koordinator, h.ExportCSV)
}
