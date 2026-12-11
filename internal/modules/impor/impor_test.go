package impor

import (
	"context"
	"errors"
	"testing"

	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
)

func TestAngkatanFromNRP(t *testing.T) {
	if a := AngkatanFromNRP("5053241013"); a == nil || *a != 2024 {
		t.Fatalf("5053241013 → %v", a)
	}
	for _, nrp := range []string{"123", "5053xx1013", ""} {
		if a := AngkatanFromNRP(nrp); a != nil {
			t.Errorf("%q seharusnya nil, dapat %d", nrp, *a)
		}
	}
}

func TestImporMenolakBerkasTidakValid(t *testing.T) {
	s := &Service{InitialPassword: "kata-sandi-awal"}
	kasus := []struct {
		nama string
		data string
	}{
		{"berkas kosong", ""},
		{"header salah", "foo,bar\nA,B\n"},
		{"tanpa data", "kode_mitra,nama,kontak_email\n"},
		{"kutip rusak", "kode_mitra,nama,kontak_email\n\"rusak,PT,email\n"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			_, err := s.Mitra(context.Background(), []byte(k.data))
			var e *response.Error
			if !errors.As(err, &e) || e.Code != "VALIDASI_GAGAL" {
				t.Fatalf("%s: ingin VALIDASI_GAGAL, dapat %v", k.nama, err)
			}
		})
	}
}

func TestImporTidakMenyentuhDBBilaCSVRusak(t *testing.T) {
	s := &Service{DB: nil, InitialPassword: "kata-sandi-awal"}
	if _, err := s.Mitra(context.Background(), []byte("header,salah\nA,B\n")); err == nil {
		t.Fatal("berkas rusak harus ditolak sebelum menyentuh database")
	}
}
