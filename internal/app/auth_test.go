package app

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/Araryarch67/Kapro-backend/internal/shared/token"
	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

func rawJSON(t *testing.T, app *fiber.App, method, path string, body any, headers map[string]string) (int, []byte) {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := app.Test(req, 30_000)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, data
}

func TestLoginBerhasil(t *testing.T) {
	e := setup(t)
	r := e.json("POST", "/api/v1/auth/login", "", map[string]string{"username": "koordinator", "password": "rahasia123"})
	if r.Status != http.StatusOK {
		t.Fatalf("login benar: %+v %s", r, r.Data)
	}
	res := decode[struct {
		Token     string `json:"token"`
		TokenType string `json:"token_type"`
	}](t, r)
	if res.Token == "" || res.TokenType != "Bearer" {
		t.Fatalf("token login tidak sah: %+v", res)
	}
	if got := e.req("GET", "/api/v1/proyek", res.Token, nil, ""); got.Status != http.StatusOK {
		t.Fatalf("token hasil login harus dapat dipakai: %+v", got)
	}
}

func TestLoginGagalPesanSama(t *testing.T) {
	e := setup(t)
	statusSalah, bodySalah := rawJSON(t, e.app, "POST", "/api/v1/auth/login",
		map[string]string{"username": "koordinator", "password": "kata-sandi-salah"}, nil)
	statusTidakAda, bodyTidakAda := rawJSON(t, e.app, "POST", "/api/v1/auth/login",
		map[string]string{"username": "pengguna-tidak-ada", "password": "rahasia123"}, nil)

	if statusSalah != http.StatusUnauthorized || statusTidakAda != http.StatusUnauthorized {
		t.Fatalf("status ingin 401 untuk kedua penyebab, dapat %d dan %d", statusSalah, statusTidakAda)
	}
	if !bytes.Equal(bodySalah, bodyTidakAda) {
		t.Fatalf("respons dua penyebab login gagal harus identik:\nsandi salah: %s\nusername tidak ada: %s", bodySalah, bodyTidakAda)
	}
	var env envelope
	if err := json.Unmarshal(bodySalah, &env); err != nil {
		t.Fatal(err)
	}
	if env.Error.Code != "KREDENSIAL_SALAH" || env.Message == "" {
		t.Fatalf("respons login gagal tidak sesuai: %+v", env)
	}
}

func TestTokenRusakAtauKedaluwarsa(t *testing.T) {
	e := setup(t)
	valid := token.Issuer{Secret: secret}.Sign
	expired, err := valid(token.User{ID: 1, Role: "koordinator", Code: "koordinator"}, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	secretLain, err := (token.Issuer{Secret: []byte("kunci-lain-yang-juga-minimal-32-karakter!!")}).
		Sign(token.User{ID: 1, Role: "koordinator", Code: "koordinator"}, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	kasus := []struct {
		nama   string
		header string
	}{
		{"token rusak", "Bearer bukan.token.jwt"},
		{"tanda tangan salah", "Bearer " + secretLain},
		{"token kedaluwarsa", "Bearer " + expired},
		{"bukan bearer", "Basic abc"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			status, body := rawJSON(t, e.app, "GET", "/api/v1/proyek", nil, map[string]string{"Authorization": k.header})
			if status != http.StatusUnauthorized {
				t.Fatalf("%s: ingin 401, dapat %d: %s", k.nama, status, body)
			}
			var env envelope
			if err := json.Unmarshal(body, &env); err != nil {
				t.Fatal(err)
			}
			if env.Error.Code != "TOKEN_TIDAK_VALID" {
				t.Fatalf("%s: ingin TOKEN_TIDAK_VALID, dapat %q", k.nama, env.Error.Code)
			}
		})
	}
}

func TestRateLimitLogin(t *testing.T) {
	e := setup(t)
	for i := 0; i < 5; i++ {
		r := e.json("POST", "/api/v1/auth/login", "", map[string]string{"username": "koordinator", "password": "salah-terus"})
		if r.Status != http.StatusUnauthorized {
			t.Fatalf("percobaan ke-%d ingin 401, dapat %d %s", i+1, r.Status, r.Error.Code)
		}
	}
	r := e.json("POST", "/api/v1/auth/login", "", map[string]string{"username": "koordinator", "password": "salah-terus"})
	if r.Status != http.StatusTooManyRequests {
		t.Fatalf("percobaan setelah batas ingin 429, dapat %d %s", r.Status, r.Error.Code)
	}
	if r.Error.Code != "TERLALU_BANYAK_PERMINTAAN" {
		t.Fatalf("kode error ingin TERLALU_BANYAK_PERMINTAAN, dapat %q", r.Error.Code)
	}
}

func TestKataSandiTersimpanSebagaiHashBcrypt(t *testing.T) {
	e := setup(t)
	var koord models.Pengguna
	if err := e.db.Where("username = ?", "koordinator").Take(&koord).Error; err != nil {
		t.Fatal(err)
	}
	if koord.PasswordHash == "rahasia123" || !strings.HasPrefix(koord.PasswordHash, "$2") {
		t.Fatalf("kata sandi seed tidak tersimpan sebagai hash bcrypt: %q", koord.PasswordHash)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(koord.PasswordHash), []byte("rahasia123")); err != nil {
		t.Fatalf("hash bcrypt harus cocok dengan kata sandi seed: %v", err)
	}

	// Akun hasil impor juga harus memakai hash bcrypt, bukan kata sandi awal apa adanya.
	koor := e.token("koordinator")
	const kataSandiAwal = "awal-123"
	lap := decode[struct {
		Berhasil int `json:"berhasil"`
	}](t, e.csv("/api/v1/impor/mitra", koor, "kode_mitra,nama,kontak_email\nMTR-009,PT Baru,baru@contoh.example\n"))
	if lap.Berhasil != 1 {
		t.Fatalf("impor mitra harus berhasil: %+v", lap)
	}
	var impor models.Pengguna
	if err := e.db.Where("username = ?", "MTR-009").Take(&impor).Error; err != nil {
		t.Fatal(err)
	}
	if impor.PasswordHash == kataSandiAwal || !strings.HasPrefix(impor.PasswordHash, "$2") {
		t.Fatalf("kata sandi hasil impor tidak tersimpan sebagai hash bcrypt: %q", impor.PasswordHash)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(impor.PasswordHash), []byte(kataSandiAwal)); err != nil {
		t.Fatalf("hash bcrypt hasil impor harus cocok dengan kata sandi awal: %v", err)
	}
	if r := e.json("POST", "/api/v1/auth/login", "", map[string]string{"username": "MTR-009", "password": kataSandiAwal}); r.Status != http.StatusOK {
		t.Fatalf("akun hasil impor harus dapat login dengan kata sandi awal: %+v", r)
	}
}

func TestLogTidakMencetakKataSandiDanAuthorization(t *testing.T) {
	e := setup(t)
	var log bytes.Buffer
	app := New(e.db, Options{
		JWTSecret:       secret,
		InitialPassword: "awal-123",
		LogOutput:       &log,
	})
	tanpaLog := &env{t: t, app: app, db: e.db}

	const kataSandi = "rahasia123"
	login := tanpaLog.json("POST", "/api/v1/auth/login", "", map[string]string{"username": "koordinator", "password": kataSandi})
	if login.Status != http.StatusOK {
		t.Fatalf("login untuk uji log: %+v", login)
	}
	tok := decode[struct {
		Token string `json:"token"`
	}](t, login).Token
	if r := tanpaLog.req("GET", "/api/v1/proyek", tok, nil, ""); r.Status != http.StatusOK {
		t.Fatalf("akses untuk uji log: %+v", r)
	}

	catatan := log.String()
	if catatan == "" {
		t.Fatal("log request harus tercatat agar dapat diperiksa")
	}
	if strings.Contains(catatan, kataSandi) {
		t.Fatalf("log tidak boleh mencetak kata sandi: %s", catatan)
	}
	if tok != "" && strings.Contains(catatan, tok) {
		t.Fatalf("log tidak boleh mencetak token/header Authorization: %s", catatan)
	}
	if strings.Contains(strings.ToLower(catatan), "authorization") {
		t.Fatalf("log tidak boleh mencetak header Authorization: %s", catatan)
	}
}
