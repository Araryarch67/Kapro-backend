package impor

import (
	"github.com/Araryarch67/Kapro-backend/internal/middleware"
	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func Register(r fiber.Router, db *gorm.DB, initialPassword string) {
	h := &Handler{Service: &Service{DB: db, InitialPassword: initialPassword}}
	g := r.Group("/impor", middleware.RequireRole(models.RoleKoordinator))
	g.Post("/mitra", h.Mitra)
	g.Post("/kelompok", h.Kelompok)
	g.Post("/anggota", h.Anggota)
	g.Post("/dosen", h.Dosen)
	g.Post("/proyek", h.Proyek)
}
