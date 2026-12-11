package config

import (
	"strings"
	"testing"
)

func TestStartMenolakJWTSecretKosong(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://pengguna:sandi@localhost:5432/kapro")
	t.Setenv("PASSWORD_AWAL", "kata-sandi-awal")
	t.Setenv("KOORDINATOR_PASSWORD", "")
	t.Setenv("JWT_SECRET", "")

	_, err := Load()
	if err == nil {
		t.Fatal("konfigurasi tanpa JWT_SECRET harus ditolak saat start")
	}
	if !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("galat harus menyebut JWT_SECRET, dapat %q", err)
	}
}

func TestStartMenolakJWTSecretTerlaluPendek(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://pengguna:sandi@localhost:5432/kapro")
	t.Setenv("PASSWORD_AWAL", "kata-sandi-awal")
	t.Setenv("KOORDINATOR_PASSWORD", "")
	t.Setenv("JWT_SECRET", "pendek")

	if _, err := Load(); err == nil {
		t.Fatal("JWT_SECRET di bawah 32 karakter harus ditolak saat start")
	}
}
