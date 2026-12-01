package preferensi

import (
	"encoding/json"
	"strings"
)

type PreferensiRequest struct {
	KodeProyek []string `json:"kode_proyek"`
}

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

type Summary struct {
	KodeKelompok string          `json:"kode_kelompok"`
	Nama         string          `json:"nama"`
	Preferensi   json.RawMessage `json:"preferensi" gorm:"type:json"`
}
