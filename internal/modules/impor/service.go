package impor

import (
	"context"
	"fmt"
	"net/mail"
	"strconv"

	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/Araryarch67/Kapro-backend/internal/modules/auth"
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
