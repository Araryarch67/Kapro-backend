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

// Bulk (M3-07): semua-atau-tidak (aturan 6). Seluruh baris divalidasi lebih dulu; bila ada yang bermasalah,
// tidak ada yang disimpan dan semua baris bermasalah dilaporkan (AC-8).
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
		if col := r.Missing("kode_kelompok", "kode_proyek"); col != "" {
			report(r.Line, "%s kosong", col)
			continue
		}
		kk := r.Cols["kode_kelompok"]
		if prev, dup := lineOf[kk]; dup {
			report(r.Line, "kelompok %s ganda (juga di baris %d)", kk, prev)
			continue
		}
		lineOf[kk] = r.Line
		groups, projects = append(groups, kk), append(projects, r.Cols["kode_proyek"])
	}

	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// kunci semua proyek yang disebut (berurutan) agar penugasan tunggal tidak menyela pemeriksaan kuota
		var ps []models.Proyek
		if err := tx.Raw(`SELECT kode_proyek, status, terpakai, kuota_kelompok FROM proyek
			WHERE kode_proyek = ANY(?::text[]) ORDER BY kode_proyek FOR UPDATE`, models.TextArray(projects)).Scan(&ps).Error; err != nil {
			return err
		}
		var ks []struct {
			KodeKelompok string
			Aktif        bool
		}
		if err := tx.Raw(`SELECT k.kode_kelompok, EXISTS (SELECT 1 FROM penugasan p WHERE p.kode_kelompok = k.kode_kelompok
			AND p.status IN ('draf','diumumkan')) AS aktif FROM kelompok k WHERE k.kode_kelompok = ANY(?::text[])`, models.TextArray(groups)).Scan(&ks).Error; err != nil {
			return err
		}
		remaining, status := map[string]int{}, map[string]string{}
		for _, p := range ps {
			remaining[p.KodeProyek], status[p.KodeProyek] = int(p.KuotaKelompok-p.Terpakai), p.Status
		}
		active := map[string]*bool{}
		for i := range ks {
			active[ks[i].KodeKelompok] = &ks[i].Aktif
		}
		for i, kk := range groups {
			line, kp := lineOf[kk], projects[i]
			switch {
			case active[kk] == nil:
				report(line, "kelompok %s tidak ditemukan", kk)
			case *active[kk]:
				report(line, "kelompok %s sudah memiliki penugasan aktif", kk)
			case status[kp] == "":
				report(line, "proyek %s tidak ditemukan", kp)
			case status[kp] != "terbit" && status[kp] != "penuh":
				report(line, "proyek %s belum terbit", kp)
			case remaining[kp] <= 0:
				report(line, "kuota proyek %s tidak cukup", kp)
			default:
				remaining[kp]--
			}
		}
		if len(problems) > 0 {
			return response.ValidationRows(fmt.Sprintf("%d baris bermasalah; tidak ada penugasan yang disimpan", len(problems)), problems)
		}
		if err := tx.Exec(`WITH ins AS (
			INSERT INTO penugasan (kode_kelompok, kode_proyek, ditetapkan_oleh, alasan)
			SELECT kk, kp, ?, 'penugasan massal' FROM unnest(?::text[], ?::text[]) AS t(kk, kp) RETURNING id, kode_proyek)
			INSERT INTO riwayat_penugasan (penugasan_id, aksi, ke_proyek, oleh, alasan)
			SELECT id, 'tugaskan', kode_proyek, ?, 'penugasan massal' FROM ins`,
			u.ID, models.TextArray(groups), models.TextArray(projects), u.ID).Error; err != nil {
			return mapWriteError(err)
		}
		return tx.Exec(`UPDATE proyek p SET terpakai = p.terpakai + c.n,
			status = CASE WHEN p.terpakai + c.n = p.kuota_kelompok THEN 'penuh' ELSE p.status END
			FROM (SELECT kp, count(*)::int AS n FROM unnest(?::text[]) AS kp GROUP BY kp) c WHERE p.kode_proyek = c.kp`,
			models.TextArray(projects)).Error
	})
	if err != nil {
		return 0, err
	}
	return len(groups), nil
}
