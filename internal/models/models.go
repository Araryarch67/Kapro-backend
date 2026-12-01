// Package models berisi entitas tabel (GORM) yang dipakai bersama oleh modul.
package models

import (
	"database/sql/driver"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Peran sesuai Kamus Data Bersama.
const (
	RoleMahasiswa   = "mahasiswa"
	RoleDosen       = "dosen"
	RoleMitra       = "mitra"
	RoleKoordinator = "koordinator"
)

// TextArray memetakan kolom TEXT[] PostgreSQL.
type TextArray []string

var pgMap = pgtype.NewMap()

func (t *TextArray) Scan(src any) error { return pgMap.SQLScanner((*[]string)(t)).Scan(src) }

func (t TextArray) Value() (driver.Value, error) {
	if t == nil {
		t = TextArray{}
	}
	buf, err := pgMap.Encode(pgtype.TextArrayOID, pgtype.TextFormatCode, []string(t), nil)
	return string(buf), err
}

type Pengguna struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	Peran        string `json:"peran"`
	Nama         string `json:"nama"`
}

func (Pengguna) TableName() string { return "pengguna" }

type Mitra struct {
	KodeMitra   string  `gorm:"primaryKey" json:"kode_mitra"`
	Nama        string  `json:"nama"`
	KontakEmail string  `json:"kontak_email"`
	Deskripsi   *string `json:"deskripsi"`
	Status      string  `gorm:"default:(-)" json:"status"`
}

func (Mitra) TableName() string { return "mitra" }

type Proyek struct {
	KodeProyek      string     `gorm:"primaryKey;default:(-)" json:"kode_proyek"`
	KodeMitra       string     `json:"kode_mitra"`
	NamaMitra       string     `gorm:"->" json:"nama_mitra,omitempty"`
	Judul           string     `json:"judul"`
	Deskripsi       string     `json:"deskripsi"`
	Teknologi       TextArray  `json:"teknologi"`
	KuotaKelompok   int16      `json:"kuota_kelompok"`
	Terpakai        int16      `gorm:"default:(-)" json:"terpakai"`
	SisaKuota       int16      `gorm:"->" json:"sisa_kuota"`
	Status          string     `gorm:"default:(-)" json:"status"`
	AlasanPenolakan *string    `json:"alasan_penolakan,omitempty"`
	DibuatPada      time.Time  `gorm:"default:(-)" json:"dibuat_pada"`
	DiterbitkanPada *time.Time `json:"diterbitkan_pada,omitempty"`
}

func (Proyek) TableName() string { return "proyek" }

// SelectProyek: proyek + nama mitra (JOIN) + sisa kuota dalam satu query, tanpa N+1.
const SelectProyek = `SELECT p.*, m.nama AS nama_mitra, p.kuota_kelompok - p.terpakai AS sisa_kuota
	FROM proyek p JOIN mitra m ON m.kode_mitra = p.kode_mitra `

type Kelompok struct {
	KodeKelompok string `gorm:"primaryKey" json:"kode_kelompok"`
	Nama         string `json:"nama"`
	Pembimbing   string `json:"pembimbing"`
}

func (Kelompok) TableName() string { return "kelompok" }

type Penugasan struct {
	ID             int64     `json:"id"`
	KodeKelompok   string    `json:"kode_kelompok"`
	KodeProyek     string    `json:"kode_proyek"`
	Status         string    `gorm:"default:(-)" json:"status"`
	DitetapkanOleh int64     `json:"ditetapkan_oleh"`
	Waktu          time.Time `gorm:"default:(-)" json:"waktu"`
	Alasan         *string   `json:"alasan,omitempty"`
}

func (Penugasan) TableName() string { return "penugasan" }

type RiwayatPenugasan struct {
	ID          int64     `json:"id"`
	PenugasanID int64     `json:"penugasan_id"`
	Aksi        string    `json:"aksi"`
	DariProyek  *string   `json:"dari_proyek"`
	KeProyek    *string   `json:"ke_proyek"`
	Oleh        int64     `json:"oleh"`
	Waktu       time.Time `gorm:"default:(-)" json:"waktu"`
	Alasan      *string   `json:"alasan"`
}

func (RiwayatPenugasan) TableName() string { return "riwayat_penugasan" }
