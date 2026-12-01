// Package validate berisi pemeriksaan masukan yang dipakai lebih dari satu modul.
package validate

import (
	"strings"
	"unicode/utf8"

	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
)

// Length: jumlah karakter (bukan byte) s berada di [min, max].
func Length(s string, min, max int) bool {
	n := utf8.RuneCountInString(s)
	return n >= min && n <= max
}

// Reason memeriksa alasan (tolak, pindah, batal): wajib 10–500 karakter; bila tidak wajib, boleh kosong (maks. 500).
// Mengembalikan nil bila kosong.
func Reason(s string, required bool) (*string, error) {
	s = strings.TrimSpace(s)
	if s == "" && !required {
		return nil, nil
	}
	if !Length(s, 10, 500) {
		return nil, response.Validation("Alasan wajib 10–500 karakter", map[string]string{"alasan": "panjang 10–500 karakter"})
	}
	return &s, nil
}

// Required mengembalikan kesalahan per kolom untuk nilai string yang kosong setelah trim.
func Required(fields map[string]string) map[string]string {
	errs := map[string]string{}
	for k, v := range fields {
		if strings.TrimSpace(v) == "" {
			errs[k] = "wajib diisi"
		}
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}
