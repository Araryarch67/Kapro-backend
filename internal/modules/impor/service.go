// Package impor: impor CSV mitra, kelompok, dan anggota (M3-01). Idempoten (upsert berdasarkan kode/NRP);
// baris valid disimpan dan baris salah dilaporkan (impor parsial sesuai kamus, berbeda dari penugasan massal).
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
	InitialPassword string // kata sandi awal akun baru hasil impor
}

type Report struct {
	Diproses int                 `json:"diproses"`
	Berhasil int                 `json:"berhasil"`
	Gagal    []response.RowError `json:"gagal"`
}

// spec mendeskripsikan satu jenis impor: kolom, kunci unik di berkas, dan cara menyimpan satu baris.
type spec struct {
	required []string
	optional []string
	key      string
	// save mengembalikan alasan penolakan baris ("" = berhasil) atau error database.
	save func(tx *gorm.DB, hash string, r csvreader.Row) (string, error)
}

// upsertUser membuat akun bila belum ada; false bila username sudah dipakai peran lain.
func upsertUser(tx *gorm.DB, hash, username, role, nama string, updateName bool) (bool, error) {
	set := "peran = pengguna.peran" // tidak mengubah apa pun, hanya agar RowsAffected = 1 bila peran sama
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
	hash, err := bcrypt.GenerateFromPassword([]byte(s.InitialPassword), auth.BcryptCost) // sekali per impor, bukan per baris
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

// Mitra: kode_mitra,nama,kontak_email → tabel mitra + akun mitra (username = kode_mitra).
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

// Kelompok: kode_kelompok,nama,pembimbing → tabel kelompok + akun dosen (username = kode_dosen).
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

// AngkatanFromNRP menurunkan angkatan dari NRP 10 digit (digit ke-5 dan ke-6 = tahun masuk, mis. 5053241013 → 2024),
// sesuai jawaban wawancara C3 no. 7; nil bila tidak dapat diturunkan.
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

// Anggota: kode_kelompok,nrp,nama[,angkatan] → anggota_kelompok + akun mahasiswa (username = nrp).
// NRP yang sama memperbarui data lama, termasuk pindah kelompok. Kolom angkatan opsional; bila kosong diturunkan dari NRP.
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
