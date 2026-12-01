package penugasan

import "github.com/Araryarch67/Kapro-backend/internal/shared/response"

var (
	ErrNotFound            = response.NotFound("PENUGASAN_TIDAK_DITEMUKAN", "penugasan tidak ditemukan")
	ErrInactive            = response.Conflict("PENUGASAN_TIDAK_AKTIF", "penugasan sudah dibatalkan")
	ErrQuotaExhausted      = response.Conflict("KUOTA_HABIS", "kuota proyek sudah habis")
	ErrProjectNotPublished = response.Conflict("PROYEK_BELUM_TERBIT", "proyek belum terbit")
	ErrGroupAssigned       = response.Conflict("KELOMPOK_SUDAH_DITUGASKAN", "kelompok sudah memiliki penugasan aktif")
	ErrGroupNotFound       = response.NotFound("KELOMPOK_TIDAK_DITEMUKAN", "kelompok tidak ditemukan")
)
