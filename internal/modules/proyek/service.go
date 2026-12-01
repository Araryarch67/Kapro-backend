// Package proyek: proyek mitra, moderasi koordinator, dan katalog (M3-02, M3-03, M3-04).
package proyek

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/Araryarch67/Kapro-backend/internal/shared/token"
	"github.com/Araryarch67/Kapro-backend/internal/shared/validate"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Service struct{ DB *gorm.DB }

func (s *Service) Create(ctx context.Context, u token.User, req ProyekRequest) (*models.Proyek, error) {
	if errs := req.Validate(true); len(errs) > 0 {
		return nil, response.Validation("Masukan proyek tidak valid", errs)
	}
	p := models.Proyek{KodeMitra: u.Code, Judul: *req.Judul, Deskripsi: *req.Deskripsi,
		Teknologi: *req.Teknologi, KuotaKelompok: int16(*req.KuotaKelompok)}
	if err := s.DB.WithContext(ctx).Create(&p).Error; err != nil {
		return nil, err
	}
	p.SisaKuota = p.KuotaKelompok - p.Terpakai
	return &p, nil
}

// lock mengambil baris proyek FOR UPDATE; mitra hanya boleh menyentuh proyeknya sendiri.
func lock(tx *gorm.DB, u token.User, kode string) (*models.Proyek, error) {
	var p models.Proyek
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("kode_proyek = ?", kode).Take(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if u.Role == models.RoleMitra && p.KodeMitra != u.Code {
		return nil, ErrNotFound // jangan bocorkan keberadaan proyek mitra lain
	}
	return &p, nil
}

func get(db *gorm.DB, kode string) (*models.Proyek, error) {
	var p models.Proyek
	err := db.Raw(models.SelectProyek+"WHERE p.kode_proyek = ?", kode).Take(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &p, err
}

// Update: mitra hanya saat draf/ditolak (revisi); judul terkunci bila ada penugasan aktif; kuota ≥ terpakai (aturan 9).
func (s *Service) Update(ctx context.Context, u token.User, kode string, req ProyekRequest) (*models.Proyek, error) {
	if errs := req.Validate(false); len(errs) > 0 {
		return nil, response.Validation("Masukan proyek tidak valid", errs)
	}
	var result *models.Proyek
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, err := lock(tx, u, kode)
		if err != nil {
			return err
		}
		switch {
		case u.Role == models.RoleMitra && p.Status != "draf" && p.Status != "ditolak":
			return ErrNotEditable.WithMessage("mitra hanya dapat mengubah proyek berstatus draf atau ditolak (revisi)")
		case p.Status == "ditutup":
			return ErrNotEditable.WithMessage("proyek sudah ditutup")
		case req.Judul != nil && *req.Judul != p.Judul && p.Terpakai > 0:
			return ErrNotEditable.WithMessage("judul tidak dapat diubah karena proyek memiliki penugasan aktif")
		case req.KuotaKelompok != nil && int16(*req.KuotaKelompok) < p.Terpakai:
			return ErrQuotaBelowActive
		}
		changes := map[string]any{} // GORM Updates hanya menerima map atau struct
		if req.Judul != nil {
			changes["judul"] = *req.Judul
		}
		if req.Deskripsi != nil {
			changes["deskripsi"] = *req.Deskripsi
		}
		if req.Teknologi != nil {
			changes["teknologi"] = models.TextArray(*req.Teknologi)
		}
		if req.KuotaKelompok != nil {
			kuota := int16(*req.KuotaKelompok)
			changes["kuota_kelompok"] = kuota
			if p.Status == "terbit" || p.Status == "penuh" { // status penuh mengikuti kuota baru
				changes["status"] = "terbit"
				if p.Terpakai == kuota {
					changes["status"] = "penuh"
				}
			}
		}
		if len(changes) > 0 {
			if err := tx.Model(&models.Proyek{}).Where("kode_proyek = ?", kode).Updates(changes).Error; err != nil {
				return err
			}
		}
		result, err = get(tx, kode)
		return err
	})
	return result, err
}

// Transition menjalankan perubahan status: ajukan, terbitkan, tolak, tutup.
func (s *Service) Transition(ctx context.Context, u token.User, kode, action, alasan string) (*models.Proyek, error) {
	reason, err := validate.Reason(alasan, action == "tolak")
	if err != nil {
		return nil, err
	}
	var result *models.Proyek
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, err := lock(tx, u, kode)
		if err != nil {
			return err
		}
		invalid := ErrInvalidStatus.WithMessage(fmt.Sprintf("proyek berstatus %s tidak dapat di-%s", p.Status, action))
		changes := map[string]any{}
		switch action {
		case "ajukan": // draf atau ditolak (revisi, jawaban wawancara C3 no. 6) → diajukan
			if p.Status != "draf" && p.Status != "ditolak" {
				return invalid
			}
			changes["status"] = "diajukan"
		case "terbitkan":
			if p.Status != "diajukan" {
				return invalid
			}
			changes["status"], changes["diterbitkan_pada"] = "terbit", time.Now()
		case "tolak":
			if p.Status != "diajukan" {
				return invalid
			}
			changes["status"], changes["alasan_penolakan"] = "ditolak", *reason
		case "tutup": // ditutup oleh mitra (jawaban wawancara C3 no. 7)
			if p.Status == "ditutup" {
				return invalid
			}
			if p.Terpakai > 0 {
				return ErrStillAssigned
			}
			changes["status"] = "ditutup"
		}
		if err := tx.Model(&models.Proyek{}).Where("kode_proyek = ?", kode).Updates(changes).Error; err != nil {
			return err
		}
		result, err = get(tx, kode)
		return err
	})
	return result, err
}

// Detail: proyek draf/diajukan/ditolak hanya untuk koordinator dan mitra pemilik; lainnya 404 agar tidak bocor.
func (s *Service) Detail(ctx context.Context, u token.User, kode string) (*models.Proyek, error) {
	p, err := get(s.DB.WithContext(ctx), kode)
	if err != nil {
		return nil, err
	}
	visible := u.Role == models.RoleKoordinator || (u.Role == models.RoleMitra && p.KodeMitra == u.Code) ||
		p.Status == "terbit" || p.Status == "penuh"
	if !visible {
		return nil, ErrNotFound
	}
	return p, nil
}

// ListByMitra: semua proyek milik mitra (semua status).
func (s *Service) ListByMitra(ctx context.Context, kodeMitra string) ([]models.Proyek, error) {
	out := []models.Proyek{}
	err := s.DB.WithContext(ctx).Raw(models.SelectProyek+"WHERE p.kode_mitra = ? ORDER BY p.dibuat_pada DESC, p.kode_proyek", kodeMitra).Scan(&out).Error
	return out, err
}

var validStatus = map[string]bool{"draf": true, "diajukan": true, "terbit": true, "ditolak": true, "penuh": true, "ditutup": true}

// ListByStatus: antrean moderasi koordinator (bawaan diajukan).
func (s *Service) ListByStatus(ctx context.Context, status string) ([]models.Proyek, error) {
	if !validStatus[status] {
		return nil, response.Validation("status tidak dikenal", map[string]string{"status": "draf | diajukan | terbit | ditolak | penuh | ditutup"})
	}
	out := []models.Proyek{}
	err := s.DB.WithContext(ctx).Raw(models.SelectProyek+"WHERE p.status = ? ORDER BY p.dibuat_pada, p.kode_proyek", status).Scan(&out).Error
	return out, err
}
