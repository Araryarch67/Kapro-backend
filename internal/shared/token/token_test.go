package token

import (
	"testing"
	"time"
)

func TestVerifikasiTokenRusakAtauKedaluwarsa(t *testing.T) {
	issuer := Issuer{Secret: []byte("kunci-tes-minimal-32-karakter-panjang!!")}
	user := User{ID: 7, Role: "koordinator", Code: "koordinator"}

	valid, err := issuer.Sign(user, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := issuer.Verify(valid); err != nil || got != user {
		t.Fatalf("token sah harus diterima: %+v %v", got, err)
	}

	expired, err := issuer.Sign(user, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	lain, err := (Issuer{Secret: []byte("kunci-lain-yang-juga-minimal-32-karakter!!")}).Sign(user, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	for nama, tok := range map[string]string{
		"rusak":        "bukan.token.jwt",
		"tanda tangan": lain,
		"kedaluwarsa":  expired,
		"kosong":       "",
	} {
		if _, err := issuer.Verify(tok); err == nil {
			t.Errorf("%s: token harus ditolak", nama)
		}
	}
}
