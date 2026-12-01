package proyek

import (
	"github.com/Araryarch67/Kapro-backend/internal/middleware"
	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// Register memasang rute modul proyek pada router /api/v1 yang sudah terautentikasi.
func Register(r fiber.Router, db *gorm.DB) {
	h := &Handler{Service: &Service{DB: db}}
	mitra := middleware.RequireRole(models.RoleMitra)
	koordinator := middleware.RequireRole(models.RoleKoordinator)

	r.Get("/proyek", h.Katalog)
	r.Post("/proyek", mitra, h.Create)
	r.Get("/proyek-saya", mitra, h.Mine)
	r.Get("/moderasi/proyek", koordinator, h.Moderation)
	r.Get("/proyek/:kode", h.Detail)
	r.Patch("/proyek/:kode", middleware.RequireRole(models.RoleMitra, models.RoleKoordinator), h.Update)
	r.Post("/proyek/:kode/ajukan", mitra, h.Transition("ajukan"))
	r.Post("/proyek/:kode/tutup", mitra, h.Transition("tutup"))
	r.Post("/proyek/:kode/terbitkan", koordinator, h.Transition("terbitkan"))
	r.Post("/proyek/:kode/tolak", koordinator, h.Transition("tolak"))
}
