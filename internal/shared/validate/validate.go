package validate

import (
	"strings"
	"unicode/utf8"

	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
)

func Length(s string, min, max int) bool {
	n := utf8.RuneCountInString(s)
	return n >= min && n <= max
}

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
