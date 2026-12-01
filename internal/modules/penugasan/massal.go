package penugasan

import (
	"context"
	"fmt"

	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/Araryarch67/Kapro-backend/internal/shared/csvreader"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/Araryarch67/Kapro-backend/internal/shared/token"
	"gorm.io/gorm"
)

func (s *Service) Bulk(ctx context.Context, u token.User, data []byte) (int, error) {
	rows, err := csvreader.Read(data, []string{"kode_kelompok", "kode_proyek"})
	if err != nil {
		return 0, err
	}
	var problems []response.RowError
	report := func(line int, format string, args ...any) {
		problems = append(problems, response.RowError{Line: line, Reason: fmt.Sprintf(format, args...)})
	}
	lineOf := map[string]int{}
	var groups, projects []string
	for _, r := range rows {
		if r.Problem != "" {
			report(r.Line, "%s", r.Problem)
			continue
		}
		if col := r.Missing("kode_kelompok", "kode_proyek"); col != "" {
			report(r.Line, "%s kosong", col)
			continue
		}
		kodeKelompok := r.Cols["kode_kelompok"]
		if prev, dup := lineOf[kodeKelompok]; dup {
			report(r.Line, "kelompok %s ganda (juga di baris %d)", kodeKelompok, prev)
			continue
		}
		lineOf[kodeKelompok] = r.Line
		groups, projects = append(groups, kodeKelompok), append(projects, r.Cols["kode_proyek"])
	}

	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var projectRows []models.Proyek
		if err := tx.Raw(`SELECT kode_proyek, status, terpakai, kuota_kelompok FROM proyek
			WHERE kode_proyek = ANY(?::text[]) ORDER BY kode_proyek FOR UPDATE`, models.TextArray(projects)).Scan(&projectRows).Error; err != nil {
			return err
		}
		var groupRows []struct {
			KodeKelompok string
			Aktif        bool
		}
		if err := tx.Raw(`SELECT k.kode_kelompok, EXISTS (SELECT 1 FROM penugasan p WHERE p.kode_kelompok = k.kode_kelompok
			AND p.status IN ('draf','diumumkan')) AS aktif FROM kelompok k WHERE k.kode_kelompok = ANY(?::text[])`, models.TextArray(groups)).Scan(&groupRows).Error; err != nil {
			return err
		}
		remaining, status := map[string]int{}, map[string]string{}
		for _, p := range projectRows {
			remaining[p.KodeProyek], status[p.KodeProyek] = int(p.KuotaKelompok-p.Terpakai), p.Status
		}
		active := map[string]*bool{}
		for i := range groupRows {
			active[groupRows[i].KodeKelompok] = &groupRows[i].Aktif
		}
		for i, kodeKelompok := range groups {
			line, kodeProyek := lineOf[kodeKelompok], projects[i]
			switch {
			case active[kodeKelompok] == nil:
				report(line, "kelompok %s tidak ditemukan", kodeKelompok)
			case *active[kodeKelompok]:
				report(line, "kelompok %s sudah memiliki penugasan aktif", kodeKelompok)
			case status[kodeProyek] == "":
				report(line, "proyek %s tidak ditemukan", kodeProyek)
			case status[kodeProyek] != "terbit" && status[kodeProyek] != "penuh":
				report(line, "proyek %s belum terbit", kodeProyek)
			case remaining[kodeProyek] <= 0:
				report(line, "kuota proyek %s tidak cukup", kodeProyek)
			default:
				remaining[kodeProyek]--
			}
		}
		if len(problems) > 0 {
			return response.ValidationRows(fmt.Sprintf("%d baris bermasalah; tidak ada penugasan yang disimpan", len(problems)), problems)
		}
		if err := tx.Exec(`WITH ins AS (
			INSERT INTO penugasan (kode_kelompok, kode_proyek, ditetapkan_oleh, alasan)
			SELECT baru.kode_kelompok, baru.kode_proyek, ?, 'penugasan massal'
			FROM unnest(?::text[], ?::text[]) AS baru(kode_kelompok, kode_proyek) RETURNING id, kode_proyek)
			INSERT INTO riwayat_penugasan (penugasan_id, aksi, ke_proyek, oleh, alasan)
			SELECT id, 'tugaskan', kode_proyek, ?, 'penugasan massal' FROM ins`,
			u.ID, models.TextArray(groups), models.TextArray(projects), u.ID).Error; err != nil {
			return mapWriteError(err)
		}
		return tx.Exec(`UPDATE proyek p SET terpakai = p.terpakai + baru.jumlah,
			status = CASE WHEN p.terpakai + baru.jumlah = p.kuota_kelompok THEN 'penuh' ELSE p.status END
			FROM (SELECT kode_proyek, count(*)::int AS jumlah FROM unnest(?::text[]) AS kode_proyek GROUP BY kode_proyek) baru
			WHERE p.kode_proyek = baru.kode_proyek`,
			models.TextArray(projects)).Error
	})
	if err != nil {
		return 0, err
	}
	return len(groups), nil
}
