package proyek

import (
	"errors"
	"strings"
	"testing"

	"github.com/Araryarch67/Kapro-backend/internal/shared/pagination"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
)

func ptr[T any](v T) *T { return &v }

func TestProyekRequestValidate(t *testing.T) {
	ok := ProyekRequest{Judul: ptr("  Sistem Antrean  "), Deskripsi: ptr(strings.Repeat("a", 20)),
		Teknologi: &[]string{"Go", " go ", "React"}, KuotaKelompok: ptr(2)}
	if errs := ok.Validate(true); len(errs) > 0 {
		t.Fatalf("masukan sah ditolak: %v", errs)
	}
	if *ok.Judul != "Sistem Antrean" || len(*ok.Teknologi) != 2 || (*ok.Teknologi)[0] != "go" {
		t.Fatalf("normalisasi salah: %q %v", *ok.Judul, *ok.Teknologi)
	}
	invalid := map[string]ProyekRequest{
		"judul":          {Judul: ptr("abc")},
		"deskripsi":      {Deskripsi: ptr("pendek")},
		"teknologi":      {Teknologi: &[]string{}},
		"kuota_kelompok": {KuotaKelompok: ptr(4)},
	}
	for field, req := range invalid {
		if errs := req.Validate(false); errs[field] == "" {
			t.Errorf("%s: seharusnya tidak valid, dapat %v", field, errs)
		}
	}
	if errs := (&ProyekRequest{}).Validate(true); len(errs) != 4 {
		t.Errorf("semua kolom wajib: %v", errs)
	}
}

func TestNormalizeKatalog(t *testing.T) {
	q := KatalogQuery{Teknologi: []string{"Go, react", ""}}
	if _, err := NormalizeKatalog(&q); err != nil {
		t.Fatal(err)
	}
	if q.Urut != "terbaru" || q.Limit != 20 || len(q.Teknologi) != 2 || q.Teknologi[1] != "react" {
		t.Fatalf("bawaan salah: %+v", q)
	}
	bad := []KatalogQuery{
		{Urut: "judul;DROP TABLE proyek"},
		{Limit: 101},
		{Q: strings.Repeat("x", 101)},
		{Cursor: "rusak!"},
		{Urut: "judul", Cursor: pagination.Encode(katalogCursor{Urut: "terbaru", Value: "2026-01-01T00:00:00Z", Kode: "PRJ-1"})},
		{Urut: "terbaru", Cursor: pagination.Encode(katalogCursor{Urut: "terbaru", Value: "abc", Kode: "PRJ-1"})},
		{Urut: "sisa_kuota", Cursor: pagination.Encode(katalogCursor{Urut: "sisa_kuota", Value: "1; DROP", Kode: "PRJ-1"})},
	}
	for _, b := range bad {
		var e *response.Error
		if _, err := NormalizeKatalog(&b); !errors.As(err, &e) || e.Code != "VALIDASI_GAGAL" {
			t.Errorf("%+v: ingin VALIDASI_GAGAL, dapat %v", b, err)
		}
	}
	good := KatalogQuery{Urut: "judul", Cursor: pagination.Encode(katalogCursor{Urut: "judul", Value: "Abc", Kode: "PRJ-000001"})}
	c, err := NormalizeKatalog(&good)
	if err != nil || c.Value != "Abc" || c.Kode != "PRJ-000001" {
		t.Fatalf("cursor bolak-balik gagal: %v %v", c, err)
	}
}

func TestEscapeLike(t *testing.T) {
	if got := EscapeLike(`50%_a\b`); got != `50\%\_a\\b` {
		t.Fatalf("got %q", got)
	}
}
