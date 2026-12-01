package preferensi

import (
	"encoding/json"
	"strings"
)

// PreferensiRequest: urutan larik = peringkat (1..3).
type PreferensiRequest struct {
	KodeProyek []string `json:"kode_proyek"`
}

// Validate: maks. 3 proyek, tidak kosong, tidak ganda (aturan 11). Status terbit dicek di service.
func (r *PreferensiRequest) Validate() map[string]string {
	if len(r.KodeProyek) > 3 {
		return map[string]string{"kode_proyek": "maksimal 3 proyek"}
	}
	seen := map[string]bool{}
	for i, k := range r.KodeProyek {
		k = strings.TrimSpace(k)
		if k == "" || seen[k] {
			return map[string]string{"kode_proyek": "kode kosong atau ganda"}
		}
		seen[k], r.KodeProyek[i] = true, k
	}
	return nil
}

type Item struct {
	KodeProyek string `json:"kode_proyek"`
	Judul      string `json:"judul"`
	Peringkat  int    `json:"peringkat"`
}

// Summary: preferensi satu kelompok untuk rekap koordinator (json_agg, bebas N+1).
type Summary struct {
	KodeKelompok string          `json:"kode_kelompok"`
	Nama         string          `json:"nama"`
	Preferensi   json.RawMessage `json:"preferensi" gorm:"type:json"`
}
