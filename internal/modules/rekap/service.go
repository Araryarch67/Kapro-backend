// Package rekap: rekap koordinator dan ekspor CSV penugasan (M3-11).
package rekap

import (
	"bytes"
	"context"
	"encoding/csv"

	"github.com/Araryarch67/Kapro-backend/internal/models"
	"gorm.io/gorm"
)

type Service struct{ DB *gorm.DB }

// UnassignedGroups: kelompok tanpa penugasan aktif (draf/diumumkan).
func (s *Service) UnassignedGroups(ctx context.Context) ([]models.Kelompok, error) {
	out := []models.Kelompok{}
	err := s.DB.WithContext(ctx).Raw(`SELECT k.* FROM kelompok k WHERE NOT EXISTS (
		SELECT 1 FROM penugasan p WHERE p.kode_kelompok = k.kode_kelompok AND p.status IN ('draf','diumumkan'))
		ORDER BY k.kode_kelompok`).Scan(&out).Error
	return out, err
}

// ProjectsWithQuota: proyek terbit yang masih bersisa kuota.
func (s *Service) ProjectsWithQuota(ctx context.Context) ([]models.Proyek, error) {
	out := []models.Proyek{}
	err := s.DB.WithContext(ctx).Raw(models.SelectProyek +
		"WHERE p.status = 'terbit' AND p.terpakai < p.kuota_kelompok ORDER BY sisa_kuota DESC, p.kode_proyek").Scan(&out).Error
	return out, err
}

// ExportCSV: penugasan yang berlaku (draf + diumumkan) dengan kolom kode_kelompok,kode_proyek (AC-10).
func (s *Service) ExportCSV(ctx context.Context) ([]byte, error) {
	var rows []struct{ KodeKelompok, KodeProyek string }
	if err := s.DB.WithContext(ctx).Raw(`SELECT kode_kelompok, kode_proyek FROM penugasan
		WHERE status IN ('draf','diumumkan') ORDER BY kode_kelompok`).Scan(&rows).Error; err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"kode_kelompok", "kode_proyek"})
	for _, r := range rows {
		_ = w.Write([]string{r.KodeKelompok, r.KodeProyek})
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}
