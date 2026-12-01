package penugasan

import (
	"strconv"

	"github.com/Araryarch67/Kapro-backend/internal/middleware"
	"github.com/Araryarch67/Kapro-backend/internal/shared/csvreader"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/gofiber/fiber/v2"
)

type Handler struct{ Service *Service }

func paramID(c *fiber.Ctx) (int64, error) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, response.Validation("id penugasan tidak valid", map[string]string{"id": "bilangan bulat positif"})
	}
	return id, nil
}

// Assign: POST /api/v1/penugasan (koordinator)
func (h *Handler) Assign(c *fiber.Ctx) error {
	var req TugaskanRequest
	if err := response.ParseBody(c, &req); err != nil {
		return err
	}
	res, err := h.Service.Assign(c.UserContext(), middleware.CurrentUser(c), req)
	if err != nil {
		return err
	}
	return response.Created(c, "Kelompok ditugaskan (draf)", res)
}

// Move: POST /api/v1/penugasan/:id/pindah (koordinator)
func (h *Handler) Move(c *fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	var req PindahRequest
	if err := response.ParseBody(c, &req); err != nil {
		return err
	}
	res, err := h.Service.Move(c.UserContext(), middleware.CurrentUser(c), id, req)
	if err != nil {
		return err
	}
	return response.OK(c, "Penugasan dipindahkan", res)
}

// Cancel: POST /api/v1/penugasan/:id/batal (koordinator)
func (h *Handler) Cancel(c *fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	var req AlasanRequest
	if err := response.ParseBody(c, &req); err != nil {
		return err
	}
	res, err := h.Service.Cancel(c.UserContext(), middleware.CurrentUser(c), id, req.Alasan)
	if err != nil {
		return err
	}
	return response.OK(c, "Penugasan dibatalkan", res)
}

// Bulk: POST /api/v1/penugasan/massal (koordinator, multipart berkas=CSV kode_kelompok,kode_proyek)
func (h *Handler) Bulk(c *fiber.Ctx) error {
	data, err := csvreader.FromForm(c, "berkas")
	if err != nil {
		return err
	}
	n, err := h.Service.Bulk(c.UserContext(), middleware.CurrentUser(c), data)
	if err != nil {
		return err
	}
	return response.Created(c, "Penugasan massal tersimpan", CountResponse{Jumlah: int64(n)})
}

// Announce: POST /api/v1/penugasan/umumkan (koordinator)
func (h *Handler) Announce(c *fiber.Ctx) error {
	n, err := h.Service.Announce(c.UserContext(), middleware.CurrentUser(c))
	if err != nil {
		return err
	}
	return response.OK(c, "Penugasan draf diumumkan", CountResponse{Jumlah: n})
}

// List: GET /api/v1/penugasan?status= (koordinator semua; dosen bimbingan yang diumumkan)
func (h *Handler) List(c *fiber.Ctx) error {
	rows, err := h.Service.List(c.UserContext(), middleware.CurrentUser(c), c.Query("status"))
	if err != nil {
		return err
	}
	return response.OK(c, "Daftar penugasan", rows)
}

// MyGroup: GET /api/v1/kelompok-saya/penugasan (mahasiswa)
func (h *Handler) MyGroup(c *fiber.Ctx) error {
	res, err := h.Service.MyGroup(c.UserContext(), middleware.CurrentUser(c))
	if err != nil {
		return err
	}
	return response.OK(c, "Penugasan kelompok Anda", res)
}

// GroupsOfProject: GET /api/v1/proyek/:kode/kelompok (mitra pemilik, koordinator)
func (h *Handler) GroupsOfProject(c *fiber.Ctx) error {
	rows, err := h.Service.GroupsOfProject(c.UserContext(), middleware.CurrentUser(c), c.Params("kode"))
	if err != nil {
		return err
	}
	return response.OK(c, "Kelompok pada proyek", rows)
}

// History: GET /api/v1/penugasan/:id/riwayat (koordinator)
func (h *Handler) History(c *fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	rows, err := h.Service.History(c.UserContext(), id)
	if err != nil {
		return err
	}
	return response.OK(c, "Riwayat penugasan kelompok", rows)
}

// HistoryAll: GET /api/v1/riwayat-penugasan?limit=&cursor= (koordinator)
func (h *Handler) HistoryAll(c *fiber.Ctx) error {
	limit, err := strconv.Atoi(c.Query("limit", "0"))
	if err != nil {
		return response.Validation("limit harus bilangan bulat", map[string]string{"limit": "1–200"})
	}
	rows, page, err := h.Service.HistoryAll(c.UserContext(), limit, c.Query("cursor"))
	if err != nil {
		return err
	}
	return response.List(c, "Riwayat penugasan", rows, page)
}
