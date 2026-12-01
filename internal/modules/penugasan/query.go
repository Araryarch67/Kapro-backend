package penugasan

import (
	"context"
	"errors"
	"time"

	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/Araryarch67/Kapro-backend/internal/modules/proyek"
	"github.com/Araryarch67/Kapro-backend/internal/shared/pagination"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/Araryarch67/Kapro-backend/internal/shared/token"
	"gorm.io/gorm"
)

const selectDetail = `SELECT pn.*, k.nama AS nama_kelompok, k.pembimbing, p.judul AS judul_proyek, p.kode_mitra, m.nama AS nama_mitra
	FROM penugasan pn JOIN kelompok k ON k.kode_kelompok = pn.kode_kelompok
	JOIN proyek p ON p.kode_proyek = pn.kode_proyek JOIN mitra m ON m.kode_mitra = p.kode_mitra `

// List (M3-09): koordinator semua (filter status); dosen hanya kelompok bimbingannya yang sudah diumumkan.
func (s *Service) List(ctx context.Context, u token.User, status string) ([]Detail, error) {
	const order = " ORDER BY pn.waktu DESC, pn.id DESC"
	db := s.DB.WithContext(ctx)
	// shortcut: tanpa paginasi (ratusan kelompok per semester); tambahkan keyset bila data tumbuh.
	switch {
	case u.Role == models.RoleDosen:
		db = db.Raw(selectDetail+"WHERE k.pembimbing = ? AND pn.status = 'diumumkan'"+order, u.Code)
	case status == "":
		db = db.Raw(selectDetail + order)
	case status == "draf" || status == "diumumkan" || status == "dibatalkan":
		db = db.Raw(selectDetail+"WHERE pn.status = ?"+order, status)
	default:
		return nil, response.Validation("status tidak dikenal", map[string]string{"status": "draf | diumumkan | dibatalkan"})
	}
	out := []Detail{}
	return out, db.Scan(&out).Error
}

// MyGroup (M3-09): penugasan kelompok mahasiswa (dari NRP di token), hanya setelah diumumkan.
func (s *Service) MyGroup(ctx context.Context, u token.User) (*Detail, error) {
	var out []Detail
	err := s.DB.WithContext(ctx).Raw(selectDetail+`JOIN anggota_kelompok a ON a.kode_kelompok = pn.kode_kelompok
		WHERE a.nrp = ? AND pn.status = 'diumumkan'`, u.Code).Scan(&out).Error
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, ErrNotFound.WithMessage("kelompok Anda belum memiliki penugasan yang diumumkan")
	}
	return &out[0], nil
}

// GroupsOfProject (M3-09): mitra pemilik (diumumkan saja, anggota hanya nama + angkatan, aturan 8) dan koordinator.
func (s *Service) GroupsOfProject(ctx context.Context, u token.User, kode string) ([]KelompokProyek, error) {
	var p models.Proyek
	err := s.DB.WithContext(ctx).Select("kode_mitra").Where("kode_proyek = ?", kode).Take(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && u.Role == models.RoleMitra && p.KodeMitra != u.Code) {
		return nil, proyek.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	statuses, member := "('draf','diumumkan')", `json_build_object('nrp', a.nrp, 'nama', a.nama, 'angkatan', a.angkatan)`
	if u.Role == models.RoleMitra {
		statuses, member = "('diumumkan')", `json_build_object('nama', a.nama, 'angkatan', a.angkatan)`
	}
	out := []KelompokProyek{}
	err = s.DB.WithContext(ctx).Raw(`SELECT k.kode_kelompok, k.nama, pn.status,
		COALESCE((SELECT json_agg(`+member+` ORDER BY a.nama) FROM anggota_kelompok a WHERE a.kode_kelompok = k.kode_kelompok), '[]') AS anggota
		FROM penugasan pn JOIN kelompok k ON k.kode_kelompok = pn.kode_kelompok
		WHERE pn.kode_proyek = ? AND pn.status IN `+statuses+` ORDER BY k.kode_kelompok`, kode).Scan(&out).Error
	return out, err
}

const selectRiwayat = `SELECT r.*, pn.kode_kelompok, u.nama AS nama_oleh FROM riwayat_penugasan r
	JOIN penugasan pn ON pn.id = r.penugasan_id JOIN pengguna u ON u.id = r.oleh `

// History (M3-10): seluruh riwayat kelompok pemilik penugasan id, termasuk penugasan sebelum dipindah.
func (s *Service) History(ctx context.Context, id int64) ([]RiwayatDetail, error) {
	var kk string
	err := s.DB.WithContext(ctx).Model(&models.Penugasan{}).Select("kode_kelompok").Where("id = ?", id).Take(&kk).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	out := []RiwayatDetail{}
	return out, s.DB.WithContext(ctx).Raw(selectRiwayat+"WHERE pn.kode_kelompok = ? ORDER BY r.waktu, r.id", kk).Scan(&out).Error
}

type riwayatCursor struct {
	Waktu time.Time `json:"w"`
	ID    int64     `json:"i"`
}

// HistoryAll (M3-10): semua riwayat, keyset (waktu, id) DESC memakai ix_riwayat_waktu.
func (s *Service) HistoryAll(ctx context.Context, limit int, cursor string) ([]RiwayatDetail, *pagination.Page, error) {
	limit, ok := pagination.Limit(limit, 50, 200)
	if !ok {
		return nil, nil, response.Validation("limit harus 1–200", map[string]string{"limit": "1–200"})
	}
	cur, found, err := pagination.Decode[riwayatCursor](cursor)
	if err != nil {
		return nil, nil, response.Validation("cursor tidak valid", map[string]string{"cursor": "tidak valid"})
	}
	if !found { // halaman pertama: pembanding nilai maksimum
		cur = riwayatCursor{Waktu: time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC), ID: 1<<63 - 1}
	}
	var total int64
	if err := s.DB.WithContext(ctx).Model(&models.RiwayatPenugasan{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}
	rows := []RiwayatDetail{}
	if err := s.DB.WithContext(ctx).Raw(selectRiwayat+"WHERE (r.waktu, r.id) < (?, ?) ORDER BY r.waktu DESC, r.id DESC LIMIT ?",
		cur.Waktu, cur.ID, limit+1).Scan(&rows).Error; err != nil {
		return nil, nil, err
	}
	rows, page := pagination.Trim(rows, limit, total, func(last RiwayatDetail) string {
		return pagination.Encode(riwayatCursor{Waktu: last.Waktu, ID: last.ID})
	})
	return rows, page, nil
}
