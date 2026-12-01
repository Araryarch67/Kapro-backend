package penugasan

import (
	"encoding/json"

	"github.com/Araryarch67/Kapro-backend/internal/models"
)

type TugaskanRequest struct {
	KodeKelompok string `json:"kode_kelompok"`
	KodeProyek   string `json:"kode_proyek"`
	Alasan       string `json:"alasan"`
}

type PindahRequest struct {
	KodeProyek string `json:"kode_proyek"`
	Alasan     string `json:"alasan"`
}

type AlasanRequest struct {
	Alasan string `json:"alasan"`
}

// Result: penugasan yang baru dibuat/dipindah beserta sisa kuota proyeknya.
type Result struct {
	Penugasan models.Penugasan `json:"penugasan"`
	SisaKuota int16            `json:"sisa_kuota"`
}

type CountResponse struct {
	Jumlah int64 `json:"jumlah"`
}

// Detail: penugasan beserta nama kelompok, pembimbing, judul proyek, dan mitra (satu query JOIN).
type Detail struct {
	models.Penugasan
	NamaKelompok string `json:"nama_kelompok"`
	Pembimbing   string `json:"pembimbing"`
	JudulProyek  string `json:"judul_proyek"`
	KodeMitra    string `json:"kode_mitra"`
	NamaMitra    string `json:"nama_mitra"`
}

// RiwayatDetail: baris riwayat beserta kelompok dan nama pelaku.
type RiwayatDetail struct {
	models.RiwayatPenugasan
	KodeKelompok string `json:"kode_kelompok"`
	NamaOleh     string `json:"nama_oleh"`
}

// KelompokProyek: kelompok yang ditugaskan ke sebuah proyek; anggota dibentuk di SQL (json_agg) agar bebas N+1.
type KelompokProyek struct {
	KodeKelompok string          `json:"kode_kelompok"`
	Nama         string          `json:"nama"`
	Status       string          `json:"status"`
	Anggota      json.RawMessage `json:"anggota" gorm:"type:json"`
}
