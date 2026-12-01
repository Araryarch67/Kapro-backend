package proyek

import "github.com/Araryarch67/Kapro-backend/internal/shared/response"

var (
	ErrNotFound         = response.NotFound("PROYEK_TIDAK_DITEMUKAN", "proyek tidak ditemukan")
	ErrNotEditable      = response.Conflict("PROYEK_TIDAK_DAPAT_DIUBAH", "proyek tidak dapat diubah")
	ErrQuotaBelowActive = response.Conflict("KUOTA_DI_BAWAH_PENUGASAN", "kuota tidak boleh di bawah jumlah penugasan aktif")
	ErrInvalidStatus    = response.Conflict("STATUS_TIDAK_SESUAI", "status proyek tidak sesuai")
	ErrStillAssigned    = response.Conflict("PROYEK_MASIH_DITUGASKAN", "proyek masih memiliki penugasan aktif")
)
