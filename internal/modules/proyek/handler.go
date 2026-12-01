package proyek

import (
	"strconv"

	"github.com/Araryarch67/Kapro-backend/internal/middleware"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/gofiber/fiber/v2"
)

type Handler struct{ Service *Service }

// Create: POST /api/v1/proyek (mitra)
func (h *Handler) Create(c *fiber.Ctx) error {
	var req ProyekRequest
	if err := response.ParseBody(c, &req); err != nil {
		return err
	}
	p, err := h.Service.Create(c.UserContext(), middleware.CurrentUser(c), req)
	if err != nil {
		return err
	}
	return response.Created(c, "Proyek dibuat sebagai draf", p)
}

// Update: PATCH /api/v1/proyek/:kode (mitra pemilik saat draf/ditolak, koordinator)
func (h *Handler) Update(c *fiber.Ctx) error {
	var req ProyekRequest
	if err := response.ParseBody(c, &req); err != nil {
		return err
	}
	p, err := h.Service.Update(c.UserContext(), middleware.CurrentUser(c), c.Params("kode"), req)
	if err != nil {
		return err
	}
	return response.OK(c, "Proyek diperbarui", p)
}

var transitionMessages = map[string]string{
	"ajukan": "Proyek diajukan ke koordinator", "terbitkan": "Proyek diterbitkan",
	"tolak": "Proyek dikembalikan untuk revisi", "tutup": "Proyek ditutup",
}

// Transition: POST /api/v1/proyek/:kode/{ajukan|terbitkan|tolak|tutup}
func (h *Handler) Transition(action string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req AlasanRequest
		if len(c.Body()) > 0 {
			if err := response.ParseBody(c, &req); err != nil {
				return err
			}
		}
		p, err := h.Service.Transition(c.UserContext(), middleware.CurrentUser(c), c.Params("kode"), action, req.Alasan)
		if err != nil {
			return err
		}
		return response.OK(c, transitionMessages[action], p)
	}
}

// Katalog: GET /api/v1/proyek?teknologi=&kode_mitra=&q=&urut=&limit=&cursor=
func (h *Handler) Katalog(c *fiber.Ctx) error {
	q := KatalogQuery{KodeMitra: c.Query("kode_mitra"), Q: c.Query("q"), Urut: c.Query("urut"), Cursor: c.Query("cursor")}
	if v := c.Query("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return response.Validation("limit harus bilangan bulat", map[string]string{"limit": "1–100"})
		}
		q.Limit = n
	}
	for _, t := range c.Context().QueryArgs().PeekMulti("teknologi") {
		q.Teknologi = append(q.Teknologi, string(t))
	}
	rows, page, err := h.Service.Katalog(c.UserContext(), q)
	if err != nil {
		return err
	}
	return response.List(c, "Katalog proyek", rows, page)
}

// Detail: GET /api/v1/proyek/:kode
func (h *Handler) Detail(c *fiber.Ctx) error {
	p, err := h.Service.Detail(c.UserContext(), middleware.CurrentUser(c), c.Params("kode"))
	if err != nil {
		return err
	}
	return response.OK(c, "Detail proyek", p)
}

// Mine: GET /api/v1/proyek-saya (mitra)
func (h *Handler) Mine(c *fiber.Ctx) error {
	rows, err := h.Service.ListByMitra(c.UserContext(), middleware.CurrentUser(c).Code)
	if err != nil {
		return err
	}
	return response.OK(c, "Proyek milik mitra", rows)
}

// Moderation: GET /api/v1/moderasi/proyek?status=diajukan (koordinator)
func (h *Handler) Moderation(c *fiber.Ctx) error {
	rows, err := h.Service.ListByStatus(c.UserContext(), c.Query("status", "diajukan"))
	if err != nil {
		return err
	}
	return response.OK(c, "Antrean moderasi proyek", rows)
}
