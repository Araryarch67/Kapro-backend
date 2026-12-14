package impor

import (
	"context"
	"fmt"
	"net/mail"
	"sort"
	"strconv"
	"strings"

	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/Araryarch67/Kapro-backend/internal/modules/auth"
	"github.com/Araryarch67/Kapro-backend/internal/modules/proyek"
	"github.com/Araryarch67/Kapro-backend/internal/shared/csvreader"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Service struct {
	DB              *gorm.DB
	InitialPassword string
}

type Report struct {
	Diproses int                 `json:"diproses"`
	Berhasil int                 `json:"berhasil"`
	Gagal    []response.RowError `json:"gagal"`
}

type spec struct {
	required []string
	optional []string
	key      string

	save func(tx *gorm.DB, hash string, r csvreader.Row) (string, error)
}

func upsertUser(tx *gorm.DB, hash, username, role, nama string, updateName bool) (bool, error) {
	set := "peran = pengguna.peran"
	if updateName {
		set = "nama = EXCLUDED.nama"
	}
	res := tx.Exec(`INSERT INTO pengguna (username, password_hash, peran, nama) VALUES (?, ?, ?, ?)
		ON CONFLICT (username) DO UPDATE SET `+set+` WHERE pengguna.peran = EXCLUDED.peran`, username, hash, role, nama)
	return res.RowsAffected == 1, res.Error
}

func (s *Service) run(ctx context.Context, data []byte, sp spec) (*Report, error) {
	rows, err := csvreader.Read(data, sp.required, sp.optional...)
	if err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(s.InitialPassword), auth.BcryptCost)
	if err != nil {
		return nil, err
	}
	rep := &Report{Diproses: len(rows), Gagal: []response.RowError{}}
	fail := func(line int, reason string) {
		rep.Gagal = append(rep.Gagal, response.RowError{Line: line, Reason: reason})
	}
	seen := map[string]int{}
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, r := range rows {
			if r.Problem != "" {
				fail(r.Line, r.Problem)
				continue
			}
			if col := r.Missing(sp.required...); col != "" {
				fail(r.Line, col+" kosong")
				continue
			}
			key := r.Cols[sp.key]
			if prev, dup := seen[key]; dup {
				fail(r.Line, fmt.Sprintf("%s %s ganda (juga di baris %d)", sp.key, key, prev))
				continue
			}
			seen[key] = r.Line
			reason, err := sp.save(tx, string(hash), r)
			if err != nil {
				return err
			}
			if reason != "" {
				fail(r.Line, reason)
				continue
			}
			rep.Berhasil++
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return rep, nil
}

func (s *Service) Mitra(ctx context.Context, data []byte) (*Report, error) {
	return s.run(ctx, data, spec{
		required: []string{"kode_mitra", "nama", "kontak_email"}, key: "kode_mitra",
		save: func(tx *gorm.DB, hash string, r csvreader.Row) (string, error) {
			if _, err := mail.ParseAddress(r.Cols["kontak_email"]); err != nil {
				return "kontak_email tidak valid", nil
			}
			ok, err := upsertUser(tx, hash, r.Cols["kode_mitra"], models.RoleMitra, r.Cols["nama"], true)
			if err != nil || !ok {
				return "username " + r.Cols["kode_mitra"] + " sudah dipakai peran lain", err
			}
			return "", tx.Exec(`INSERT INTO mitra (kode_mitra, nama, kontak_email) VALUES (?, ?, ?)
				ON CONFLICT (kode_mitra) DO UPDATE SET nama = EXCLUDED.nama, kontak_email = EXCLUDED.kontak_email`,
				r.Cols["kode_mitra"], r.Cols["nama"], r.Cols["kontak_email"]).Error
		},
	})
}

func (s *Service) Kelompok(ctx context.Context, data []byte) (*Report, error) {
	return s.run(ctx, data, spec{
		required: []string{"kode_kelompok", "nama", "pembimbing"}, key: "kode_kelompok",
		save: func(tx *gorm.DB, hash string, r csvreader.Row) (string, error) {
			ok, err := upsertUser(tx, hash, r.Cols["pembimbing"], models.RoleDosen, r.Cols["pembimbing"], false)
			if err != nil || !ok {
				return "username " + r.Cols["pembimbing"] + " sudah dipakai peran lain", err
			}
			return "", tx.Exec(`INSERT INTO kelompok (kode_kelompok, nama, pembimbing) VALUES (?, ?, ?)
				ON CONFLICT (kode_kelompok) DO UPDATE SET nama = EXCLUDED.nama, pembimbing = EXCLUDED.pembimbing`,
				r.Cols["kode_kelompok"], r.Cols["nama"], r.Cols["pembimbing"]).Error
		},
	})
}

func AngkatanFromNRP(nrp string) *int {
	if len(nrp) != 10 {
		return nil
	}
	yy, err := strconv.Atoi(nrp[4:6])
	if err != nil {
		return nil
	}
	n := 2000 + yy
	return &n
}

func (s *Service) Anggota(ctx context.Context, data []byte) (*Report, error) {
	return s.run(ctx, data, spec{
		required: []string{"kode_kelompok", "nrp", "nama"}, optional: []string{"angkatan"}, key: "nrp",
		save: func(tx *gorm.DB, hash string, r csvreader.Row) (string, error) {
			angkatan := AngkatanFromNRP(r.Cols["nrp"])
			if v := r.Cols["angkatan"]; v != "" {
				n, err := strconv.Atoi(v)
				if err != nil || n < 2000 || n > 2100 {
					return "angkatan tidak valid", nil
				}
				angkatan = &n
			}
			var exists int64
			if err := tx.Model(&models.Kelompok{}).Where("kode_kelompok = ?", r.Cols["kode_kelompok"]).Count(&exists).Error; err != nil {
				return "", err
			}
			if exists == 0 {
				return "kelompok " + r.Cols["kode_kelompok"] + " tidak ditemukan", nil
			}
			ok, err := upsertUser(tx, hash, r.Cols["nrp"], models.RoleMahasiswa, r.Cols["nama"], true)
			if err != nil || !ok {
				return "username " + r.Cols["nrp"] + " sudah dipakai peran lain", err
			}
			return "", tx.Exec(`INSERT INTO anggota_kelompok (kode_kelompok, nrp, nama, angkatan) VALUES (?, ?, ?, ?)
				ON CONFLICT (nrp) DO UPDATE SET kode_kelompok = EXCLUDED.kode_kelompok, nama = EXCLUDED.nama,
				angkatan = COALESCE(EXCLUDED.angkatan, anggota_kelompok.angkatan)`,
				r.Cols["kode_kelompok"], r.Cols["nrp"], r.Cols["nama"], angkatan).Error
		},
	})
}

func (s *Service) Dosen(ctx context.Context, data []byte) (*Report, error) {
	return s.run(ctx, data, spec{
		required: []string{"kode_dosen", "nama"}, optional: []string{"email"}, key: "kode_dosen",
		save: func(tx *gorm.DB, hash string, r csvreader.Row) (string, error) {
			if v := r.Cols["email"]; v != "" {
				if _, err := mail.ParseAddress(v); err != nil {
					return "email tidak valid", nil
				}
			}
			ok, err := upsertUser(tx, hash, r.Cols["kode_dosen"], models.RoleDosen, r.Cols["nama"], true)
			if err != nil || !ok {
				return "username " + r.Cols["kode_dosen"] + " sudah dipakai peran lain", err
			}
			return "", nil
		},
	})
}

// Proyek dari CSV koordinator langsung berstatus terbit; kode_proyek mengikuti berkas (data client).
func (s *Service) Proyek(ctx context.Context, data []byte) (*Report, error) {
	return s.run(ctx, data, spec{
		required: []string{"kode_proyek", "kode_mitra", "judul", "deskripsi", "teknologi"}, optional: []string{"kuota_kelompok"}, key: "kode_proyek",
		save: func(tx *gorm.DB, _ string, r csvreader.Row) (string, error) {
			kuota := 1
			if v := r.Cols["kuota_kelompok"]; v != "" {
				n, err := strconv.Atoi(v)
				if err != nil {
					return "kuota_kelompok tidak valid", nil
				}
				kuota = n
			}
			judul, deskripsi, teknologi := r.Cols["judul"], r.Cols["deskripsi"], strings.Split(r.Cols["teknologi"], ";")
			req := proyek.ProyekRequest{Judul: &judul, Deskripsi: &deskripsi, Teknologi: &teknologi, KuotaKelompok: &kuota}
			if errs := req.Validate(true); len(errs) > 0 {
				keys := make([]string, 0, len(errs))
				for k := range errs {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				return keys[0] + ": " + errs[keys[0]], nil
			}
			var mitra int64
			if err := tx.Model(&models.Mitra{}).Where("kode_mitra = ?", r.Cols["kode_mitra"]).Count(&mitra).Error; err != nil {
				return "", err
			}
			if mitra == 0 {
				return "mitra " + r.Cols["kode_mitra"] + " tidak ditemukan", nil
			}
			res := tx.Exec(`INSERT INTO proyek (kode_proyek, kode_mitra, judul, deskripsi, teknologi, kuota_kelompok, status, diterbitkan_pada)
				VALUES (?, ?, ?, ?, ?, ?, 'terbit', now())
				ON CONFLICT (kode_proyek) DO UPDATE SET judul = EXCLUDED.judul, deskripsi = EXCLUDED.deskripsi,
					teknologi = EXCLUDED.teknologi, kuota_kelompok = EXCLUDED.kuota_kelompok,
					status = CASE WHEN proyek.status IN ('terbit','penuh')
						THEN CASE WHEN proyek.terpakai = EXCLUDED.kuota_kelompok THEN 'penuh' ELSE 'terbit' END
						ELSE proyek.status END
				WHERE proyek.kode_mitra = EXCLUDED.kode_mitra AND proyek.terpakai <= EXCLUDED.kuota_kelompok`,
				r.Cols["kode_proyek"], r.Cols["kode_mitra"], *req.Judul, *req.Deskripsi, models.TextArray(*req.Teknologi), kuota)
			if res.Error != nil {
				return "", res.Error
			}
			if res.RowsAffected == 0 {
				return "proyek " + r.Cols["kode_proyek"] + " milik mitra lain atau kuota di bawah penugasan aktif", nil
			}
			return "", nil
		},
	})
}
