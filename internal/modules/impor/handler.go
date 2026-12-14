package impor

import (
	"context"

	"github.com/Araryarch67/Kapro-backend/internal/shared/csvreader"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	Service *Service
}

type importFunc func(context.Context, []byte) (*Report, error)

func (h *Handler) Mitra(c *fiber.Ctx) error    { return handle(c, "mitra", h.Service.Mitra) }
func (h *Handler) Kelompok(c *fiber.Ctx) error { return handle(c, "kelompok", h.Service.Kelompok) }
func (h *Handler) Anggota(c *fiber.Ctx) error  { return handle(c, "anggota", h.Service.Anggota) }
func (h *Handler) Dosen(c *fiber.Ctx) error    { return handle(c, "dosen", h.Service.Dosen) }
func (h *Handler) Proyek(c *fiber.Ctx) error   { return handle(c, "proyek", h.Service.Proyek) }

func handle(c *fiber.Ctx, jenis string, run importFunc) error {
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
