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

type Result struct {
	Penugasan models.Penugasan `json:"penugasan"`
	SisaKuota int16            `json:"sisa_kuota"`
}

type CountResponse struct {
	Jumlah int64 `json:"jumlah"`
}

type Detail struct {
	models.Penugasan
	NamaKelompok string `json:"nama_kelompok"`
	Pembimbing   string `json:"pembimbing"`
	JudulProyek  string `json:"judul_proyek"`
	KodeMitra    string `json:"kode_mitra"`
	NamaMitra    string `json:"nama_mitra"`
}

type RiwayatDetail struct {
	models.RiwayatPenugasan
	KodeKelompok string `json:"kode_kelompok"`
	NamaOleh     string `json:"nama_oleh"`
}

type KelompokProyek struct {
	KodeKelompok string          `json:"kode_kelompok"`
	Nama         string          `json:"nama"`
	Status       string          `json:"status"`
	Anggota      json.RawMessage `json:"anggota" gorm:"type:json"`
}
