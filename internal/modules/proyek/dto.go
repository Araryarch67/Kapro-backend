package proyek

import (
	"strings"

	"github.com/Araryarch67/Kapro-backend/internal/shared/validate"
)

// ProyekRequest: body POST (semua wajib) dan PATCH (yang dikirim saja) /api/v1/proyek.
type ProyekRequest struct {
	Judul         *string   `json:"judul"`
	Deskripsi     *string   `json:"deskripsi"`
	Teknologi     *[]string `json:"teknologi"`
	KuotaKelompok *int      `json:"kuota_kelompok"`
}

// Validate memangkas, menormalkan teknologi (huruf kecil, tanpa duplikat), dan mengembalikan kesalahan per kolom (E6).
func (r *ProyekRequest) Validate(required bool) map[string]string {
	errs := map[string]string{}
	if r.Judul != nil {
		v := strings.TrimSpace(*r.Judul)
		r.Judul = &v
		if !validate.Length(v, 5, 200) {
			errs["judul"] = "panjang 5–200 karakter"
		}
	} else if required {
		errs["judul"] = "wajib diisi"
	}
	if r.Deskripsi != nil {
		v := strings.TrimSpace(*r.Deskripsi)
		r.Deskripsi = &v
		if !validate.Length(v, 20, 5000) {
			errs["deskripsi"] = "panjang 20–5000 karakter"
		}
	} else if required {
		errs["deskripsi"] = "wajib diisi"
	}
	if r.Teknologi != nil {
		seen, out := map[string]bool{}, []string{}
		for _, t := range *r.Teknologi {
			t = strings.ToLower(strings.TrimSpace(t))
			if !validate.Length(t, 1, 40) {
				errs["teknologi"] = "tiap butir 1–40 karakter"
			} else if !seen[t] {
				seen[t] = true
				out = append(out, t)
			}
		}
		if len(out) < 1 || len(out) > 10 {
			errs["teknologi"] = "1–10 butir"
		}
		r.Teknologi = &out
	} else if required {
		errs["teknologi"] = "wajib diisi"
	}
	if r.KuotaKelompok != nil {
		if *r.KuotaKelompok < 1 || *r.KuotaKelompok > 3 {
			errs["kuota_kelompok"] = "bilangan bulat 1–3"
		}
	} else if required {
		errs["kuota_kelompok"] = "wajib diisi"
	}
	return errs
}

// AlasanRequest: body opsional untuk transisi status (wajib untuk tolak).
type AlasanRequest struct {
	Alasan string `json:"alasan"`
}

// KatalogQuery: parameter GET /api/v1/proyek.
type KatalogQuery struct {
	Teknologi []string
	KodeMitra string
	Q         string
	Urut      string
	Limit     int
	Cursor    string
}
