package rekap

import (
	"github.com/Araryarch67/Kapro-backend/internal/middleware"
	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func Register(r fiber.Router, db *gorm.DB) {
	h := &Handler{Service: &Service{DB: db}}
	koordinator := middleware.RequireRole(models.RoleKoordinator)

	r.Get("/rekap/kelompok-belum-ditugaskan", koordinator, h.UnassignedGroups)
	r.Get("/rekap/proyek-bersisa", koordinator, h.ProjectsWithQuota)
	r.Get("/ekspor/penugasan.csv", koordinator, h.ExportCSV)
}
