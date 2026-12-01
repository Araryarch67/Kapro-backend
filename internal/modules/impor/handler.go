package impor

import (
	"context"

	"github.com/Araryarch67/Kapro-backend/internal/middleware"
	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/Araryarch67/Kapro-backend/internal/shared/csvreader"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type importFunc func(context.Context, []byte) (*Report, error)

// handle: POST /api/v1/impor/{jenis} (koordinator, multipart berkas=CSV)
func handle(jenis string, run importFunc) fiber.Handler {
	return func(c *fiber.Ctx) error {
		data, err := csvreader.FromForm(c, "berkas")
		if err != nil {
			return err
		}
		rep, err := run(c.UserContext(), data)
		if err != nil {
			return err
		}
		return response.OK(c, "Impor "+jenis+" selesai", rep)
	}
}

// Register memasang rute modul impor pada router /api/v1 yang sudah terautentikasi.
func Register(r fiber.Router, db *gorm.DB, initialPassword string) {
	s := &Service{DB: db, InitialPassword: initialPassword}
	g := r.Group("/impor", middleware.RequireRole(models.RoleKoordinator))
	g.Post("/mitra", handle("mitra", s.Mitra))
	g.Post("/kelompok", handle("kelompok", s.Kelompok))
	g.Post("/anggota", handle("anggota", s.Anggota))
}
