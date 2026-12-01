package penugasan

import (
	"github.com/Araryarch67/Kapro-backend/internal/middleware"
	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// Register memasang rute modul penugasan pada router /api/v1 yang sudah terautentikasi.
func Register(r fiber.Router, db *gorm.DB) {
	h := &Handler{Service: &Service{DB: db}}
	koordinator := middleware.RequireRole(models.RoleKoordinator)

	r.Post("/penugasan", koordinator, h.Assign)
	r.Post("/penugasan/massal", koordinator, h.Bulk)
	r.Post("/penugasan/umumkan", koordinator, h.Announce)
	r.Get("/penugasan", middleware.RequireRole(models.RoleKoordinator, models.RoleDosen), h.List)
	r.Post("/penugasan/:id/pindah", koordinator, h.Move)
	r.Post("/penugasan/:id/batal", koordinator, h.Cancel)
	r.Get("/penugasan/:id/riwayat", koordinator, h.History)
	r.Get("/riwayat-penugasan", koordinator, h.HistoryAll)
	r.Get("/kelompok-saya/penugasan", middleware.RequireRole(models.RoleMahasiswa), h.MyGroup)
	r.Get("/proyek/:kode/kelompok", middleware.RequireRole(models.RoleMitra, models.RoleKoordinator), h.GroupsOfProject)
}
