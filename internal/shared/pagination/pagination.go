// Package pagination: paginasi berbasis kunci (keyset) dengan cursor buram base64(JSON).
package pagination

import (
	"encoding/base64"
	"encoding/json"
	"errors"
)

// Page adalah meta paginasi di setiap respons daftar.
type Page struct {
	Limit      int     `json:"limit"`
	Total      int64   `json:"total"`
	NextCursor *string `json:"next_cursor"`
}

var ErrInvalidCursor = errors.New("cursor tidak valid")

// Encode membungkus posisi terakhir (kunci urut) menjadi cursor buram.
func Encode[T any](pos T) string {
	b, _ := json.Marshal(pos)
	return base64.RawURLEncoding.EncodeToString(b)
}

// Decode membuka cursor; string kosong mengembalikan nilai nol dan ok=false.
func Decode[T any](cursor string) (pos T, ok bool, err error) {
	if cursor == "" {
		return pos, false, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil || json.Unmarshal(b, &pos) != nil {
		return pos, false, ErrInvalidCursor
	}
	return pos, true, nil
}

// Limit menerapkan bawaan bila 0 dan memeriksa batas 1..max.
func Limit(n, def, max int) (int, bool) {
	if n == 0 {
		return def, true
	}
	return n, n >= 1 && n <= max
}

// Trim memotong hasil query LIMIT n+1 dan membuat Page; next dipanggil dengan baris terakhir bila masih ada halaman berikut.
func Trim[T any](rows []T, limit int, total int64, next func(last T) string) ([]T, *Page) {
	page := &Page{Limit: limit, Total: total}
	if len(rows) > limit {
		rows = rows[:limit]
		c := next(rows[len(rows)-1])
		page.NextCursor = &c
	}
	return rows, page
}
