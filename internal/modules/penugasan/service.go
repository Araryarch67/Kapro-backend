// Package penugasan: menugaskan, memindahkan, membatalkan, massal, mengumumkan, dan riwayat (M3-05..M3-10).
package penugasan

import (
	"context"
	"errors"
	"strings"

	"github.com/Araryarch67/Kapro-backend/internal/database"
	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/Araryarch67/Kapro-backend/internal/modules/proyek"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/Araryarch67/Kapro-backend/internal/shared/token"
	"github.com/Araryarch67/Kapro-backend/internal/shared/validate"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Service struct{ DB *gorm.DB }

// takeQuota mengecek dan menambah terpakai dalam SATU UPDATE bersyarat (aman dari race, aturan 3).
// 0 baris → dibedakan: proyek tidak ada (404), kuota habis (409), atau belum terbit (409).
func takeQuota(tx *gorm.DB, kode string) (int16, error) {
	var r struct{ Terpakai, KuotaKelompok int16 }
	res := tx.Raw(`UPDATE proyek SET terpakai = terpakai + 1,
		status = CASE WHEN terpakai + 1 = kuota_kelompok THEN 'penuh' ELSE status END
		WHERE kode_proyek = ? AND status = 'terbit' AND terpakai < kuota_kelompok
		RETURNING terpakai, kuota_kelompok`, kode).Scan(&r)
	if res.Error != nil {
		return 0, res.Error
	}
	if res.RowsAffected == 1 {
		return r.KuotaKelompok - r.Terpakai, nil
	}
	var p models.Proyek
	err := tx.Select("status").Where("kode_proyek = ?", kode).Take(&p).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return 0, proyek.ErrNotFound
	case err != nil:
		return 0, err
	case p.Status == "terbit" || p.Status == "penuh":
		return 0, ErrQuotaExhausted
	default:
		return 0, ErrProjectNotPublished
	}
}

// releaseQuota mengurangi terpakai; proyek penuh kembali terbit (aturan 5).
func releaseQuota(tx *gorm.DB, kode string) error {
	return tx.Exec(`UPDATE proyek SET terpakai = terpakai - 1,
		status = CASE WHEN status = 'penuh' THEN 'terbit' ELSE status END WHERE kode_proyek = ?`, kode).Error
}

// mapWriteError: pelanggaran indeks unik parsial → 409; FK kelompok → 404.
func mapWriteError(err error) error {
	switch database.PgCode(err) {
	case "23505":
		return ErrGroupAssigned
	case "23503":
		return ErrGroupNotFound
	}
	return err
}

// lockActive mengunci baris penugasan; yang sudah dibatalkan → 409 PENUGASAN_TIDAK_AKTIF.
func lockActive(tx *gorm.DB, id int64) (*models.Penugasan, error) {
	var p models.Penugasan
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Take(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if p.Status == "dibatalkan" {
		return nil, ErrInactive
	}
	return &p, nil
}

func cancel(tx *gorm.DB, p *models.Penugasan, reason *string) error {
	return tx.Model(&models.Penugasan{}).Where("id = ?", p.ID).
		Updates(map[string]any{"status": "dibatalkan", "alasan": reason}).Error
}

// Assign (M3-05): kuota diambil, penugasan draf dibuat, riwayat dicatat — satu transaksi.
func (s *Service) Assign(ctx context.Context, u token.User, req TugaskanRequest) (*Result, error) {
	kk, kp := strings.TrimSpace(req.KodeKelompok), strings.TrimSpace(req.KodeProyek)
	if errs := validate.Required(map[string]string{"kode_kelompok": kk, "kode_proyek": kp}); errs != nil {
		return nil, response.Validation("Masukan penugasan tidak valid", errs)
	}
	reason, err := validate.Reason(req.Alasan, false)
	if err != nil {
		return nil, err
	}
	var result Result
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		sisa, err := takeQuota(tx, kp)
		if err != nil {
			return err
		}
		p := models.Penugasan{KodeKelompok: kk, KodeProyek: kp, DitetapkanOleh: u.ID, Alasan: reason}
		if err := tx.Create(&p).Error; err != nil {
			return mapWriteError(err)
		}
		result = Result{Penugasan: p, SisaKuota: sisa}
		return tx.Create(&models.RiwayatPenugasan{PenugasanID: p.ID, Aksi: "tugaskan", KeProyek: &kp, Oleh: u.ID, Alasan: reason}).Error
	})
	return &result, err
}

// Move (M3-06): batalkan lama + buat baru dalam satu transaksi; tujuan penuh → semua kembali seperti semula (AC-6).
func (s *Service) Move(ctx context.Context, u token.User, id int64, req PindahRequest) (*Result, error) {
	target := strings.TrimSpace(req.KodeProyek)
	if target == "" {
		return nil, response.Validation("kode_proyek tujuan wajib diisi", map[string]string{"kode_proyek": "wajib diisi"})
	}
	reason, err := validate.Reason(req.Alasan, true)
	if err != nil {
		return nil, err
	}
	var result Result
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		old, err := lockActive(tx, id)
		if err != nil {
			return err
		}
		if old.KodeProyek == target {
			return response.Validation("Proyek tujuan sama dengan proyek saat ini", map[string]string{"kode_proyek": "harus berbeda"})
		}
		// kunci kedua proyek berurutan menurut kode agar pemindahan bersilangan (A→B, B→A) tidak deadlock
		if err := tx.Exec(`SELECT 1 FROM proyek WHERE kode_proyek IN (?, ?) ORDER BY kode_proyek FOR UPDATE`, old.KodeProyek, target).Error; err != nil {
			return err
		}
		sisa, err := takeQuota(tx, target)
		if err != nil {
			return err
		}
		if err := cancel(tx, old, reason); err != nil {
			return err
		}
		if err := releaseQuota(tx, old.KodeProyek); err != nil {
			return err
		}
		moved := models.Penugasan{KodeKelompok: old.KodeKelompok, KodeProyek: target, Status: old.Status, DitetapkanOleh: u.ID, Alasan: reason}
		if err := tx.Create(&moved).Error; err != nil {
			return mapWriteError(err)
		}
		result = Result{Penugasan: moved, SisaKuota: sisa}
		return tx.Create(&models.RiwayatPenugasan{PenugasanID: moved.ID, Aksi: "pindah", DariProyek: &old.KodeProyek, KeProyek: &target, Oleh: u.ID, Alasan: reason}).Error
	})
	return &result, err
}

// Cancel (M3-06): status dibatalkan, kuota dikembalikan, riwayat beralasan (AC-7).
func (s *Service) Cancel(ctx context.Context, u token.User, id int64, alasan string) (*models.Penugasan, error) {
	reason, err := validate.Reason(alasan, true)
	if err != nil {
		return nil, err
	}
	var result *models.Penugasan
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, err := lockActive(tx, id)
		if err != nil {
			return err
		}
		if err := cancel(tx, p, reason); err != nil {
			return err
		}
		if err := releaseQuota(tx, p.KodeProyek); err != nil {
			return err
		}
		p.Status, p.Alasan, result = "dibatalkan", reason, p
		return tx.Create(&models.RiwayatPenugasan{PenugasanID: p.ID, Aksi: "batal", DariProyek: &p.KodeProyek, Oleh: u.ID, Alasan: reason}).Error
	})
	return result, err
}

// Announce (M3-08): satu pernyataan (CTE) sehingga atomik; draf yang dibuat setelahnya tetap draf (aturan 7).
func (s *Service) Announce(ctx context.Context, u token.User) (int64, error) {
	res := s.DB.WithContext(ctx).Exec(`WITH u AS (
		UPDATE penugasan SET status = 'diumumkan' WHERE status = 'draf' RETURNING id, kode_proyek)
		INSERT INTO riwayat_penugasan (penugasan_id, aksi, ke_proyek, oleh) SELECT id, 'umumkan', kode_proyek, ? FROM u`, u.ID)
	return res.RowsAffected, res.Error
}
