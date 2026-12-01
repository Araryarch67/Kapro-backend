// Package preferensi: preferensi proyek kelompok (maks. 3, berperingkat) dan rekapnya (M3-12, opsional).
package preferensi

import (
	"context"
	"errors"

	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/Araryarch67/Kapro-backend/internal/modules/penugasan"
	"github.com/Araryarch67/Kapro-backend/internal/shared/token"
	"gorm.io/gorm"
)

type Service struct{ DB *gorm.DB }

// groupOf: kelompok mahasiswa diambil dari NRP di token, bukan dari klien.
func groupOf(db *gorm.DB, nrp string) (string, error) {
	var kk string
	err := db.Table("anggota_kelompok").Select("kode_kelompok").Where("nrp = ?", nrp).Take(&kk).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", penugasan.ErrGroupNotFound.WithMessage("anda belum terdaftar di kelompok mana pun")
	}
	return kk, err
}

func (s *Service) Mine(ctx context.Context, u token.User) ([]Item, error) {
	db := s.DB.WithContext(ctx)
	kk, err := groupOf(db, u.Code)
	if err != nil {
		return nil, err
	}
	out := []Item{}
	err = db.Raw(`SELECT pr.kode_proyek, p.judul, pr.peringkat FROM preferensi pr JOIN proyek p ON p.kode_proyek = pr.kode_proyek
		WHERE pr.kode_kelompok = ? ORDER BY pr.peringkat`, kk).Scan(&out).Error
	return out, err
}

// Replace mengganti seluruh preferensi kelompok dalam satu transaksi; hanya proyek terbit (aturan 11).
func (s *Service) Replace(ctx context.Context, u token.User, kodeProyek []string) ([]Item, error) {
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		kk, err := groupOf(tx, u.Code)
		if err != nil {
			return err
		}
		if len(kodeProyek) > 0 {
			var published int64
			if err := tx.Model(&models.Proyek{}).Where("kode_proyek = ANY(?::text[]) AND status IN ('terbit','penuh')",
				models.TextArray(kodeProyek)).Count(&published).Error; err != nil {
				return err
			}
			if int(published) != len(kodeProyek) {
				return penugasan.ErrProjectNotPublished
			}
		}
		if err := tx.Exec(`DELETE FROM preferensi WHERE kode_kelompok = ?`, kk).Error; err != nil {
			return err
		}
		for i, kp := range kodeProyek {
			if err := tx.Exec(`INSERT INTO preferensi (kode_kelompok, kode_proyek, peringkat) VALUES (?, ?, ?)`, kk, kp, i+1).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Mine(ctx, u)
}

// Summary: rekap preferensi semua kelompok untuk koordinator.
func (s *Service) Summary(ctx context.Context) ([]Summary, error) {
	out := []Summary{}
	err := s.DB.WithContext(ctx).Raw(`SELECT k.kode_kelompok, k.nama,
		json_agg(json_build_object('kode_proyek', pr.kode_proyek, 'judul', p.judul, 'peringkat', pr.peringkat) ORDER BY pr.peringkat) AS preferensi
		FROM preferensi pr JOIN kelompok k ON k.kode_kelompok = pr.kode_kelompok JOIN proyek p ON p.kode_proyek = pr.kode_proyek
		GROUP BY k.kode_kelompok, k.nama ORDER BY k.kode_kelompok`).Scan(&out).Error
	return out, err
}
