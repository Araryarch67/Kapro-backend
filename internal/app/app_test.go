package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Araryarch67/Kapro-backend/db"
	"github.com/Araryarch67/Kapro-backend/internal/database"
	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/Araryarch67/Kapro-backend/internal/modules/auth"
	"github.com/Araryarch67/Kapro-backend/internal/modules/impor"
	"github.com/Araryarch67/Kapro-backend/internal/modules/penugasan"
	"github.com/Araryarch67/Kapro-backend/internal/shared/pagination"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/Araryarch67/Kapro-backend/internal/shared/token"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

var secret = []byte("kunci-tes-minimal-32-karakter-panjang!!")

type env struct {
	t   *testing.T
	app *fiber.App
	db  *gorm.DB
}

type envelope struct {
	Success bool            `json:"success"`
	Status  int             `json:"status"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	Meta    struct {
		Pagination pagination.Page `json:"pagination"`
	} `json:"meta"`
	Error struct {
		Code   string              `json:"code"`
		Fields map[string]string   `json:"fields"`
		Rows   []response.RowError `json:"rows"`
	} `json:"error"`
	queries string
}

var (
	setupOnce sync.Once
	sharedDB  *gorm.DB
)

func setup(t *testing.T) *env {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi; tes integrasi dilewati")
	}
	setupOnce.Do(func() {
		g, err := database.Open(url)
		if err != nil {
			t.Fatal(err)
		}
		if err := database.Migrate(g, db.Migrations, false); err != nil {
			t.Fatal(err)
		}
		sharedDB = g
	})
	// Fixture tes sengaja terpisah dari 900_seed.sql (data client) agar tes stabil.
	seed, err := os.ReadFile("testdata/seed.sql")
	if err != nil {
		t.Fatal(err)
	}
	reset := `TRUNCATE riwayat_penugasan, penugasan, anggota_kelompok, kelompok, proyek, mitra, pengguna RESTART IDENTITY CASCADE;
		ALTER SEQUENCE proyek_seq RESTART;`
	if err := sharedDB.Exec(reset + string(seed)).Error; err != nil {
		t.Fatal(err)
	}
	return &env{t: t, db: sharedDB, app: New(sharedDB, Options{JWTSecret: secret, InitialPassword: "awal-123", DisableLog: true})}
}

func (e *env) token(username string) string {
	var p models.Pengguna
	if err := e.db.Where("username = ?", username).Take(&p).Error; err != nil {
		e.t.Fatal(err)
	}
	tok, _ := token.Issuer{Secret: secret}.Sign(token.User{ID: p.ID, Role: p.Peran, Code: p.Username}, time.Hour)
	return tok
}

func (e *env) req(method, path, tok string, body io.Reader, contentType string) envelope {
	e.t.Helper()
	r := httptest.NewRequest(method, path, body)
	if tok != "" {
		r.Header.Set("Authorization", "Bearer "+tok)
	}
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	res, err := e.app.Test(r, 30_000)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	var env envelope
	if strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(raw, &env); err != nil {
			e.t.Fatalf("respons bukan envelope JSON: %s", raw)
		}
	} else {
		env.Data = raw
	}
	env.Status = res.StatusCode
	env.queries = res.Header.Get("X-Query-Count")
	return env
}

func (e *env) json(method, path, tok string, body any) envelope {
	b, _ := json.Marshal(body)
	if body == nil {
		b = nil
	}
	return e.req(method, path, tok, bytes.NewReader(b), "application/json")
}

func (e *env) csv(path, tok, content string) envelope {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	f, _ := w.CreateFormFile("berkas", "data.csv")
	f.Write([]byte(content))
	w.Close()
	return e.req(http.MethodPost, path, tok, &buf, w.FormDataContentType())
}

func expect(t *testing.T, got envelope, status int, code string) {
	t.Helper()
	if got.Status != status || got.Error.Code != code {
		t.Fatalf("ingin %d %s, dapat %d %s: %s %s", status, code, got.Status, got.Error.Code, got.Message, got.Data)
	}
}

func decode[T any](t *testing.T, e envelope) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(e.Data, &v); err != nil {
		t.Fatalf("decode %s: %v", e.Data, err)
	}
	return v
}

func (e *env) terpakai(kode string) (n int16, status string) {
	var p models.Proyek
	e.db.Where("kode_proyek = ?", kode).Take(&p)
	return p.Terpakai, p.Status
}

type cekProyek struct {
	KodeProyek string
	Status     string
	Terpakai   int64
	Kuota      int64
	Aktif      int64
}

type cekAksi struct {
	Aksi   string
	Jumlah int64
}

type cekKelompok struct {
	KodeKelompok string
	Aktif        int64
}

func (e *env) periksaInvarian(inginRiwayat map[string]int64) error {
	var proyek []cekProyek
	if err := e.db.Raw(`SELECT p.kode_proyek, p.status, p.terpakai, p.kuota_kelompok AS kuota,
		(SELECT count(*) FROM penugasan pn WHERE pn.kode_proyek = p.kode_proyek
			AND pn.status IN ('draf','diumumkan')) AS aktif
		FROM proyek p ORDER BY p.kode_proyek`).Scan(&proyek).Error; err != nil {
		return fmt.Errorf("baca proyek: %w", err)
	}
	for _, p := range proyek {
		if p.Terpakai != p.Aktif {
			return fmt.Errorf("invarian terpakai: proyek %s terpakai=%d tetapi penugasan aktif=%d", p.KodeProyek, p.Terpakai, p.Aktif)
		}
		if (p.Status == "penuh") != (p.Terpakai == p.Kuota) {
			return fmt.Errorf("invarian status: proyek %s status=%s terpakai=%d kuota=%d", p.KodeProyek, p.Status, p.Terpakai, p.Kuota)
		}
	}
	var ganda []cekKelompok
	if err := e.db.Raw(`SELECT kode_kelompok, count(*) AS aktif FROM penugasan
		WHERE status IN ('draf','diumumkan') GROUP BY kode_kelompok HAVING count(*) > 1`).Scan(&ganda).Error; err != nil {
		return fmt.Errorf("baca penugasan aktif: %w", err)
	}
	if len(ganda) > 0 {
		return fmt.Errorf("invarian kelompok: %s memiliki %d penugasan aktif", ganda[0].KodeKelompok, ganda[0].Aktif)
	}
	if inginRiwayat == nil {
		return nil
	}
	var aksi []cekAksi
	if err := e.db.Raw(`SELECT aksi, count(*) AS jumlah FROM riwayat_penugasan GROUP BY aksi`).Scan(&aksi).Error; err != nil {
		return fmt.Errorf("baca riwayat: %w", err)
	}
	got := map[string]int64{}
	for _, a := range aksi {
		got[a.Aksi] = a.Jumlah
	}
	for _, nama := range []string{"tugaskan", "pindah", "batal", "umumkan"} {
		if got[nama] != inginRiwayat[nama] {
			return fmt.Errorf("invarian riwayat: aksi %s ingin %d baris, dapat %d", nama, inginRiwayat[nama], got[nama])
		}
	}
	for nama, n := range got {
		if _, ok := inginRiwayat[nama]; !ok {
			return fmt.Errorf("invarian riwayat: aksi tak terduga %s (%d baris)", nama, n)
		}
	}
	return nil
}

func (e *env) cekInvarian(inginRiwayat map[string]int64) {
	e.t.Helper()
	if err := e.periksaInvarian(inginRiwayat); err != nil {
		e.t.Fatal(err)
	}
}

func TestInvarianMenolakTerpakaiRusak(t *testing.T) {
	e := setup(t)
	if err := e.periksaInvarian(map[string]int64{}); err != nil {
		t.Fatalf("data awal harus invarian: %v", err)
	}
	if err := e.db.Exec(`UPDATE proyek SET terpakai = 1 WHERE kode_proyek = 'PRJ-000001'`).Error; err != nil {
		t.Fatal(err)
	}
	err := e.periksaInvarian(nil)
	if err == nil || !strings.Contains(err.Error(), "terpakai") {
		t.Fatalf("terpakai yang dirusak manual harus terdeteksi, dapat %v", err)
	}
	if err := e.db.Exec(`UPDATE proyek SET terpakai = 0 WHERE kode_proyek = 'PRJ-000001'`).Error; err != nil {
		t.Fatal(err)
	}
	if err := e.periksaInvarian(nil); err != nil {
		t.Fatalf("data yang dipulihkan harus invarian: %v", err)
	}
}

func TestHealthzDanEnvelope(t *testing.T) {
	e := setup(t)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	res, err := e.app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 {
		t.Fatalf("healthz status: %d", res.StatusCode)
	}
	var h struct {
		Success bool `json:"success"`
		Status  int  `json:"status"`
		Data    struct {
			Status   string `json:"status"`
			Database struct {
				Status    string `json:"status"`
				LatencyMs int64  `json:"latency_ms"`
			} `json:"database"`
			UptimeSeconds int64  `json:"uptime_seconds"`
			Timestamp     string `json:"timestamp"`
		} `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&h); err != nil {
		t.Fatal(err)
	}
	if !h.Success || h.Status != 200 || h.Data.Status != "ok" || h.Data.Database.Status != "ok" || h.Data.Timestamp == "" {
		t.Fatalf("healthz body: %+v", h)
	}
	expect(t, e.req("GET", "/api/v1/proyek", "", nil, ""), 401, "TOKEN_TIDAK_VALID")
	expect(t, e.req("GET", "/tidak-ada", "", nil, ""), 404, "TIDAK_DITEMUKAN")
	expect(t, e.json("POST", "/api/v1/auth/login", "", "bukan objek"), 422, "VALIDASI_GAGAL")
	expect(t, e.json("POST", "/api/v1/auth/login", "", map[string]string{"username": "koordinator", "password": "salah"}), 401, "KREDENSIAL_SALAH")
	ok := e.json("POST", "/api/v1/auth/login", "", map[string]string{"username": "koordinator", "password": "rahasia123"})
	if ok.Status != 200 || decode[struct{ Token string }](t, ok).Token == "" {
		t.Fatalf("login: %+v", ok)
	}
}

func TestAC1KatalogHanyaTerbit(t *testing.T) {
	e := setup(t)
	mhs, koor := e.token("5099000001"), e.token("koordinator")
	r := e.req("GET", "/api/v1/proyek", mhs, nil, "")
	if r.Meta.Pagination.Total != 4 {
		t.Fatalf("total awal ingin 4, dapat %d", r.Meta.Pagination.Total)
	}
	expect(t, e.req("GET", "/api/v1/proyek/PRJ-000006", mhs, nil, ""), 404, "PROYEK_TIDAK_DITEMUKAN")
	if r := e.json("POST", "/api/v1/proyek/PRJ-000005/terbitkan", koor, nil); r.Status != 200 {
		t.Fatalf("terbitkan: %+v", r)
	}
	if r := e.req("GET", "/api/v1/proyek", mhs, nil, ""); r.Meta.Pagination.Total != 5 {
		t.Fatalf("setelah terbit ingin 5, dapat %d", r.Meta.Pagination.Total)
	}
}

func TestAC2FilterDanPaginasi(t *testing.T) {
	e := setup(t)
	mhs := e.token("5099000001")
	cases := map[string]int64{
		"teknologi=react": 2, "teknologi=go,react": 2, "teknologi=flutter&teknologi=laravel": 2, "teknologi=rust": 0,
		"q=kasir": 1, "q=%25": 0, "kode_mitra=MTR-001": 2,
	}
	for qs, want := range cases {
		if r := e.req("GET", "/api/v1/proyek?"+qs, mhs, nil, ""); r.Meta.Pagination.Total != want {
			t.Errorf("%s: total ingin %d, dapat %d", qs, want, r.Meta.Pagination.Total)
		}
	}
	for _, urut := range []string{"terbaru", "judul", "sisa_kuota"} {
		seen, cursor := map[string]bool{}, ""
		for page := 0; page < 5; page++ {
			r := e.req("GET", "/api/v1/proyek?limit=3&urut="+urut+"&cursor="+cursor, mhs, nil, "")
			if r.queries != "2" {
				t.Errorf("urut=%s: ingin 2 query, dapat %s", urut, r.queries)
			}
			for _, p := range decode[[]models.Proyek](t, r) {
				if seen[p.KodeProyek] {
					t.Fatalf("urut=%s: %s muncul ganda", urut, p.KodeProyek)
				}
				seen[p.KodeProyek] = true
			}
			if r.Meta.Pagination.NextCursor == nil {
				break
			}
			cursor = *r.Meta.Pagination.NextCursor
		}
		if len(seen) != 4 {
			t.Errorf("urut=%s: ingin 4 proyek, dapat %d", urut, len(seen))
		}
	}
	expect(t, e.req("GET", "/api/v1/proyek?urut=judul;DROP", mhs, nil, ""), 422, "VALIDASI_GAGAL")
}

func TestAC3AC4Kuota(t *testing.T) {
	e := setup(t)
	koor := e.token("koordinator")
	r := e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": "KLP-01", "kode_proyek": "PRJ-000002"})
	if r.Status != 201 {
		t.Fatalf("tugaskan: %+v %s", r, r.Data)
	}
	if n, st := e.terpakai("PRJ-000002"); n != 1 || st != "penuh" {
		t.Fatalf("ingin terpakai 1 penuh, dapat %d %s", n, st)
	}
	e.cekInvarian(map[string]int64{"tugaskan": 1})
	expect(t, e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": "KLP-02", "kode_proyek": "PRJ-000002"}), 409, "KUOTA_HABIS")
	expect(t, e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": "KLP-01", "kode_proyek": "PRJ-000001"}), 409, "KELOMPOK_SUDAH_DITUGASKAN")
	expect(t, e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": "KLP-02", "kode_proyek": "PRJ-000006"}), 409, "PROYEK_BELUM_TERBIT")
	expect(t, e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": "KLP-99", "kode_proyek": "PRJ-000001"}), 404, "KELOMPOK_TIDAK_DITEMUKAN")
	if n, _ := e.terpakai("PRJ-000001"); n != 0 {
		t.Fatalf("kuota PRJ-000001 harus kembali 0 setelah rollback, dapat %d", n)
	}
	e.cekInvarian(map[string]int64{"tugaskan": 1})
}

// Proyek berkuota 2 (seperti PRJ-2026-1-002 di data client): dua kelompok masuk, ketiga KUOTA_HABIS.
func TestKuotaDua(t *testing.T) {
	e := setup(t)
	mitra, koor := e.token("MTR-001"), e.token("koordinator")
	r := e.json("POST", "/api/v1/proyek", mitra, map[string]any{"judul": "Proyek Kuota Dua", "deskripsi": "Deskripsi proyek berkuota dua kelompok.", "teknologi": []string{"go"}, "kuota_kelompok": 2})
	if r.Status != 201 || decode[models.Proyek](t, r).KuotaKelompok != 2 {
		t.Fatalf("buat proyek kuota 2: %+v %s", r, r.Data)
	}
	kode := decode[models.Proyek](t, r).KodeProyek
	e.json("POST", "/api/v1/proyek/"+kode+"/ajukan", mitra, nil)
	e.json("POST", "/api/v1/proyek/"+kode+"/terbitkan", koor, nil)
	for i, klp := range []string{"KLP-01", "KLP-02"} {
		r := e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": klp, "kode_proyek": kode})
		if r.Status != 201 || decode[penugasan.Result](t, r).SisaKuota != int16(1-i) {
			t.Fatalf("tugaskan %s: %+v %s", klp, r, r.Data)
		}
	}
	if n, st := e.terpakai(kode); n != 2 || st != "penuh" {
		t.Fatalf("ingin 2/penuh, dapat %d/%s", n, st)
	}
	expect(t, e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": "KLP-03", "kode_proyek": kode}), 409, "KUOTA_HABIS")
	e.cekInvarian(map[string]int64{"tugaskan": 2})
}

func TestAC5Paralel(t *testing.T) {
	e := setup(t)
	koor := e.token("koordinator")
	for i := 0; i < 20; i++ {
		e.db.Exec(`INSERT INTO kelompok VALUES (?, ?, 'DSN-001')`, fmt.Sprintf("PAR-%02d", i), "Paralel")
	}
	var wg sync.WaitGroup
	hasil := make(chan envelope, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			hasil <- e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": fmt.Sprintf("PAR-%02d", i), "kode_proyek": "PRJ-000004"})
		}(i)
	}
	wg.Wait()
	close(hasil)
	sukses, habis := 0, 0
	for r := range hasil {
		switch {
		case r.Status == 201:
			sukses++
		case r.Error.Code == "KUOTA_HABIS":
			habis++
		default:
			t.Errorf("respons tak terduga: %d %s", r.Status, r.Error.Code)
		}
	}
	if sukses != 1 || habis != 19 {
		t.Fatalf("ingin 1 sukses + 19 KUOTA_HABIS, dapat %d + %d", sukses, habis)
	}
	var aktif int64
	e.db.Model(&models.Penugasan{}).Where("kode_proyek = 'PRJ-000004' AND status <> 'dibatalkan'").Count(&aktif)
	n, st := e.terpakai("PRJ-000004")
	if n != 1 || st != "penuh" || aktif != 1 {
		t.Fatalf("invarian terpakai=%d status=%s aktif=%d", n, st, aktif)
	}
	e.cekInvarian(map[string]int64{"tugaskan": 1})
}

func TestAC6AC7PindahBatal(t *testing.T) {
	e := setup(t)
	koor := e.token("koordinator")
	a := decode[penugasan.Result](t, e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": "KLP-01", "kode_proyek": "PRJ-000001"}))
	e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": "KLP-02", "kode_proyek": "PRJ-000002"})
	id := a.Penugasan.ID
	e.cekInvarian(map[string]int64{"tugaskan": 2})

	expect(t, e.json("POST", fmt.Sprintf("/api/v1/penugasan/%d/pindah", id), koor, map[string]string{"kode_proyek": "PRJ-000001", "alasan": "minat kelompok berubah"}), 422, "VALIDASI_GAGAL")
	expect(t, e.json("POST", fmt.Sprintf("/api/v1/penugasan/%d/pindah", id), koor, map[string]string{"kode_proyek": "PRJ-000002", "alasan": "minat kelompok berubah"}), 409, "KUOTA_HABIS")
	var p models.Penugasan
	e.db.Take(&p, id)
	asalN, asalSt := e.terpakai("PRJ-000001")
	tujuanN, tujuanSt := e.terpakai("PRJ-000002")
	if p.Status != "draf" || p.KodeProyek != "PRJ-000001" || asalN != 1 || asalSt != "penuh" || tujuanN != 1 || tujuanSt != "penuh" {
		t.Fatalf("pindah gagal harus utuh: %+v asal=%d/%s tujuan=%d/%s", p, asalN, asalSt, tujuanN, tujuanSt)
	}
	awal := decode[[]penugasan.RiwayatDetail](t, e.req("GET", fmt.Sprintf("/api/v1/penugasan/%d/riwayat", id), koor, nil, ""))
	if len(awal) != 1 || awal[0].Aksi != "tugaskan" {
		t.Fatalf("riwayat pindah gagal harus utuh: %+v", awal)
	}
	e.cekInvarian(map[string]int64{"tugaskan": 2})

	r := e.json("POST", fmt.Sprintf("/api/v1/penugasan/%d/pindah", id), koor, map[string]string{"kode_proyek": "PRJ-000003", "alasan": "minat kelompok berubah"})
	if r.Status != 200 {
		t.Fatalf("pindah: %+v", r)
	}
	baru := decode[penugasan.Result](t, r).Penugasan.ID
	if n, st := e.terpakai("PRJ-000001"); n != 0 || st != "terbit" {
		t.Fatalf("kuota proyek lama harus kembali, dapat %d/%s", n, st)
	}
	if n, st := e.terpakai("PRJ-000003"); n != 1 || st != "penuh" {
		t.Fatalf("kuota proyek tujuan harus terpakai, dapat %d/%s", n, st)
	}
	e.cekInvarian(map[string]int64{"tugaskan": 2, "pindah": 1})

	expect(t, e.json("POST", fmt.Sprintf("/api/v1/penugasan/%d/batal", baru), koor, map[string]string{"alasan": "pendek"}), 422, "VALIDASI_GAGAL")
	if r := e.json("POST", fmt.Sprintf("/api/v1/penugasan/%d/batal", baru), koor, map[string]string{"alasan": "kelompok mengundurkan diri"}); r.Status != 200 {
		t.Fatalf("batal: %+v", r)
	}
	if n, st := e.terpakai("PRJ-000003"); n != 0 || st != "terbit" {
		t.Fatalf("batal harus mengembalikan kuota, dapat %d/%s", n, st)
	}
	e.cekInvarian(map[string]int64{"tugaskan": 2, "pindah": 1, "batal": 1})
	expect(t, e.json("POST", fmt.Sprintf("/api/v1/penugasan/%d/batal", baru), koor, map[string]string{"alasan": "kelompok mengundurkan diri"}), 409, "PENUGASAN_TIDAK_AKTIF")
	e.cekInvarian(map[string]int64{"tugaskan": 2, "pindah": 1, "batal": 1})

	riw := decode[[]penugasan.RiwayatDetail](t, e.req("GET", fmt.Sprintf("/api/v1/penugasan/%d/riwayat", id), koor, nil, ""))
	if len(riw) != 3 || riw[2].Aksi != "batal" || riw[2].Alasan == nil || *riw[2].Alasan != "kelompok mengundurkan diri" {
		t.Fatalf("riwayat salah: %+v", riw)
	}
	e.cekInvarian(map[string]int64{"tugaskan": 2, "pindah": 1, "batal": 1})
	if err := e.db.Exec(`UPDATE riwayat_penugasan SET alasan = 'ubah'`).Error; err == nil {
		t.Fatal("riwayat harus menolak UPDATE")
	}
	if err := e.db.Exec(`DELETE FROM riwayat_penugasan`).Error; err == nil {
		t.Fatal("riwayat harus menolak DELETE")
	}
}

// T23: pindah dan batal bersamaan pada penugasan yang sama -> tepat satu berhasil.
func TestPindahDanBatalBersamaan(t *testing.T) {
	e := setup(t)
	koor := e.token("koordinator")
	for round := 0; round < 5; round++ {
		a := decode[penugasan.Result](t, e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": "KLP-01", "kode_proyek": "PRJ-000001"}))
		var wg sync.WaitGroup
		res := make(chan envelope, 2)
		for _, aksi := range []string{"pindah", "batal"} {
			wg.Add(1)
			go func(aksi string) {
				defer wg.Done()
				res <- e.json("POST", fmt.Sprintf("/api/v1/penugasan/%d/%s", a.Penugasan.ID, aksi), koor, map[string]string{"kode_proyek": "PRJ-000002", "alasan": "uji pindah dan batal"})
			}(aksi)
		}
		wg.Wait()
		close(res)
		sukses := 0
		for r := range res {
			if r.Status == 200 {
				sukses++
			} else {
				expect(t, r, 409, "PENUGASAN_TIDAK_AKTIF")
			}
		}
		if sukses != 1 {
			t.Fatalf("putaran %d: ingin tepat 1 sukses, dapat %d", round, sukses)
		}
		e.cekInvarian(nil)
		var aktif []models.Penugasan
		e.db.Where("kode_kelompok = 'KLP-01' AND status <> 'dibatalkan'").Find(&aktif)
		for _, p := range aktif {
			e.json("POST", fmt.Sprintf("/api/v1/penugasan/%d/batal", p.ID), koor, map[string]string{"alasan": "bersihkan putaran"})
		}
		for _, kode := range []string{"PRJ-000001", "PRJ-000002"} {
			if n, _ := e.terpakai(kode); n != 0 {
				t.Fatalf("putaran %d: %s terpakai=%d", round, kode, n)
			}
		}
	}
}

func TestPindahBersilanganParalel(t *testing.T) {
	e := setup(t)
	koor := e.token("koordinator")
	a := decode[penugasan.Result](t, e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": "KLP-01", "kode_proyek": "PRJ-000001"}))
	b := decode[penugasan.Result](t, e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": "KLP-02", "kode_proyek": "PRJ-000003"}))
	e.cekInvarian(map[string]int64{"tugaskan": 2})
	// Dua kelompok pada proyek penuh mencoba saling pindah bersamaan: tidak boleh deadlock, keduanya 409 KUOTA_HABIS.
	var wgCross sync.WaitGroup
	crossRes := make(chan envelope, 2)
	for _, tc := range []struct {
		id     int64
		target string
	}{{a.Penugasan.ID, "PRJ-000003"}, {b.Penugasan.ID, "PRJ-000001"}} {
		wgCross.Add(1)
		go func(id int64, target string) {
			defer wgCross.Done()
			crossRes <- e.json("POST", fmt.Sprintf("/api/v1/penugasan/%d/pindah", id), koor, map[string]string{"kode_proyek": target, "alasan": "uji pindah bersilangan"})
		}(tc.id, tc.target)
	}
	wgCross.Wait()
	close(crossRes)
	for r := range crossRes {
		expect(t, r, 409, "KUOTA_HABIS")
	}
	e.cekInvarian(map[string]int64{"tugaskan": 2})

	// Dua kelompok berebut pindah ke proyek kosong yang sama selama 10 putaran.
	ids := []int64{a.Penugasan.ID, b.Penugasan.ID}
	free := "PRJ-000002"
	for round := 0; round < 10; round++ {
		var wg sync.WaitGroup
		type resItem struct {
			idx int
			env envelope
		}
		results := make(chan resItem, 2)
		for idx, id := range ids {
			wg.Add(1)
			go func(idx int, id int64) {
				defer wg.Done()
				results <- resItem{idx, e.json("POST", fmt.Sprintf("/api/v1/penugasan/%d/pindah", id), koor, map[string]string{"kode_proyek": free, "alasan": "uji berebut pindah"})}
			}(idx, id)
		}
		wg.Wait()
		close(results)
		sukses, habis := 0, 0
		for item := range results {
			switch {
			case item.env.Status == 200:
				sukses++
				ids[item.idx] = decode[penugasan.Result](t, item.env).Penugasan.ID
			case item.env.Error.Code == "KUOTA_HABIS":
				habis++
			default:
				t.Fatalf("putaran %d: respons tak terduga %d %s", round, item.env.Status, item.env.Error.Code)
			}
		}
		if sukses != 1 || habis != 1 {
			t.Fatalf("putaran %d: ingin 1 sukses + 1 KUOTA_HABIS, dapat %d + %d", round, sukses, habis)
		}
		e.cekInvarian(map[string]int64{"tugaskan": 2, "pindah": int64(round + 1)})
		for _, kode := range []string{"PRJ-000001", "PRJ-000002", "PRJ-000003"} {
			if n, _ := e.terpakai(kode); n == 0 {
				free = kode
				break
			}
		}
	}
	totalAktif := int64(0)
	for _, kode := range []string{"PRJ-000001", "PRJ-000002", "PRJ-000003"} {
		var aktif int64
		e.db.Model(&models.Penugasan{}).Where("kode_proyek = ? AND status <> 'dibatalkan'", kode).Count(&aktif)
		if n, _ := e.terpakai(kode); int64(n) != aktif {
			t.Fatalf("%s: terpakai=%d aktif=%d", kode, n, aktif)
		}
		totalAktif += aktif
	}
	if totalAktif != 2 {
		t.Fatalf("ingin total 2 penugasan aktif, dapat %d", totalAktif)
	}
	e.cekInvarian(map[string]int64{"tugaskan": 2, "pindah": 10})
}

func TestAC8Massal(t *testing.T) {
	e := setup(t)
	koor := e.token("koordinator")
	r := e.csv("/api/v1/penugasan/massal", koor, "kode_kelompok,kode_proyek\nKLP-01,PRJ-000001\nKLP-99,PRJ-000001\nKLP-01,PRJ-000003\nKLP-02,PRJ-000006\n")
	expect(t, r, 422, "VALIDASI_GAGAL")
	if len(r.Error.Rows) != 3 {
		t.Fatalf("ingin 3 baris bermasalah, dapat %+v", r.Error.Rows)
	}
	var n int64
	e.db.Model(&models.Penugasan{}).Count(&n)
	if n != 0 {
		t.Fatalf("tidak boleh ada penugasan tersimpan, ada %d", n)
	}
	e.cekInvarian(map[string]int64{})
	r = e.csv("/api/v1/penugasan/massal", koor, "kode_kelompok,kode_proyek\nKLP-01,PRJ-000001\nKLP-02,PRJ-000002\nKLP-03,PRJ-000003\n")
	if r.Status != 201 || decode[struct{ Jumlah int }](t, r).Jumlah != 3 {
		t.Fatalf("massal sah: %+v %s", r, r.Data)
	}
	if n, st := e.terpakai("PRJ-000001"); n != 1 || st != "penuh" {
		t.Fatalf("PRJ-000001 ingin 1 penuh, dapat %d %s", n, st)
	}
	e.cekInvarian(map[string]int64{"tugaskan": 3})
	r = e.csv("/api/v1/penugasan/massal", koor, "kode_kelompok,kode_proyek\nKLP-04,PRJ-000001\n")
	if len(r.Error.Rows) != 1 || !strings.Contains(r.Error.Rows[0].Reason, "kuota") {
		t.Fatalf("kuota tidak cukup harus dilaporkan: %+v", r.Error)
	}
	e.cekInvarian(map[string]int64{"tugaskan": 3})
}

func TestAC9Visibilitas(t *testing.T) {
	e := setup(t)
	koor, mhs, mitraA, mitraB, dsn := e.token("koordinator"), e.token("5099000001"), e.token("MTR-001"), e.token("MTR-002"), e.token("DSN-001")
	e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": "KLP-01", "kode_proyek": "PRJ-000001"})
	e.cekInvarian(map[string]int64{"tugaskan": 1})

	expect(t, e.req("GET", "/api/v1/kelompok-saya/penugasan", mhs, nil, ""), 404, "PENUGASAN_TIDAK_DITEMUKAN")
	if r := e.req("GET", "/api/v1/proyek/PRJ-000001/kelompok", mitraA, nil, ""); len(decode[[]penugasan.KelompokProyek](t, r)) != 0 {
		t.Fatalf("mitra tidak boleh melihat draf: %s", r.Data)
	}
	if r := e.req("GET", "/api/v1/penugasan", dsn, nil, ""); len(decode[[]penugasan.Detail](t, r)) != 0 {
		t.Fatal("dosen tidak boleh melihat draf")
	}

	if r := e.json("POST", "/api/v1/penugasan/umumkan", koor, nil); decode[struct{ Jumlah int }](t, r).Jumlah != 1 {
		t.Fatalf("umumkan: %s", r.Data)
	}
	e.cekInvarian(map[string]int64{"tugaskan": 1, "umumkan": 1})
	if r := e.json("POST", "/api/v1/penugasan/umumkan", koor, nil); decode[struct{ Jumlah int }](t, r).Jumlah != 0 {
		t.Fatalf("umumkan kedua harus 0: %s", r.Data)
	}
	if r := e.req("GET", "/api/v1/kelompok-saya/penugasan", mhs, nil, ""); r.Status != 200 {
		t.Fatalf("mahasiswa harus melihat setelah diumumkan: %+v", r)
	}
	r := e.req("GET", "/api/v1/proyek/PRJ-000001/kelompok", mitraA, nil, "")
	if !strings.Contains(string(r.Data), "Andi Pratama") || strings.Contains(string(r.Data), "5099000001") {
		t.Fatalf("mitra harus melihat nama tanpa NRP: %s", r.Data)
	}
	expect(t, e.req("GET", "/api/v1/proyek/PRJ-000001/kelompok", mitraB, nil, ""), 404, "PROYEK_TIDAK_DITEMUKAN")
	if r := e.req("GET", "/api/v1/penugasan", dsn, nil, ""); len(decode[[]penugasan.Detail](t, r)) != 1 {
		t.Fatal("dosen harus melihat bimbingannya setelah diumumkan")
	}
	if r := e.req("GET", "/api/v1/penugasan", e.token("DSN-002"), nil, ""); len(decode[[]penugasan.Detail](t, r)) != 0 {
		t.Fatal("dosen lain tidak boleh melihat")
	}
}

type ujiOtorisasi struct {
	nama   string
	method string
	path   string
	body   any
	csv    string
	mentah bool
	siap   func(e *env, peran, tok string) string
	peran  map[string]int
}

func (u ujiOtorisasi) kirim(e *env, path, tok string) envelope {
	if u.csv != "" {
		return e.csv(path, tok, u.csv)
	}
	if u.method == http.MethodGet {
		return e.req(u.method, path, tok, nil, "")
	}
	return e.json(u.method, path, tok, u.body)
}

func penggunaPeran(peran string) string {
	switch peran {
	case models.RoleMahasiswa:
		return "5099000001"
	case models.RoleDosen:
		return "DSN-001"
	case models.RoleMitra:
		return "MTR-001"
	default:
		return "koordinator"
	}
}

func (e *env) siapkanDraf(tok string) string {
	r := e.json("POST", "/api/v1/proyek", tok, map[string]any{
		"judul": "Proyek Uji Otorisasi", "deskripsi": "Deskripsi proyek untuk uji matriks otorisasi.", "teknologi": []string{"go"},
	})
	if r.Status != 201 {
		e.t.Fatalf("siapkan draf: %+v %s", r, r.Data)
	}
	return decode[models.Proyek](e.t, r).KodeProyek
}

func (e *env) siapkanPenugasan(kelompok, proyek string) int64 {
	r := e.json("POST", "/api/v1/penugasan", e.token("koordinator"), map[string]string{"kode_kelompok": kelompok, "kode_proyek": proyek})
	if r.Status != 201 {
		e.t.Fatalf("siapkan penugasan: %+v %s", r, r.Data)
	}
	return decode[penugasan.Result](e.t, r).Penugasan.ID
}

func (e *env) siapkanPengumuman() {
	r := e.json("POST", "/api/v1/penugasan/umumkan", e.token("koordinator"), nil)
	if r.Status != 200 {
		e.t.Fatalf("siapkan pengumuman: %+v %s", r, r.Data)
	}
}

func matriksOtorisasi() []ujiOtorisasi {
	semua := map[string]int{
		models.RoleMahasiswa: 200, models.RoleDosen: 200, models.RoleMitra: 200, models.RoleKoordinator: 200,
	}
	koordinator := map[string]int{models.RoleKoordinator: 200}
	mitra := map[string]int{models.RoleMitra: 201}
	return []ujiOtorisasi{
		{nama: "impor mitra", method: http.MethodPost, path: "/api/v1/impor/mitra",
			csv: "kode_mitra,nama,kontak_email\nMTR-009,PT Uji,uji@contoh.example\n", peran: koordinator},
		{nama: "impor kelompok", method: http.MethodPost, path: "/api/v1/impor/kelompok",
			csv: "kode_kelompok,nama,pembimbing\nKLP-09,Kelompok Uji,DSN-001\n", peran: koordinator},
		{nama: "impor anggota", method: http.MethodPost, path: "/api/v1/impor/anggota",
			csv: "kode_kelompok,nrp,nama\nKLP-01,5099000099,Uji Anggota\n", peran: koordinator},
		{nama: "katalog proyek", method: http.MethodGet, path: "/api/v1/proyek", peran: semua},
		{nama: "buat proyek", method: http.MethodPost, path: "/api/v1/proyek",
			body: map[string]any{"judul": "Proyek Baru Matriks", "deskripsi": "Deskripsi proyek baru untuk uji matriks.", "teknologi": []string{"go"}}, peran: mitra},
		{nama: "proyek saya", method: http.MethodGet, path: "/api/v1/proyek-saya", peran: map[string]int{models.RoleMitra: 200}},
		{nama: "moderasi proyek", method: http.MethodGet, path: "/api/v1/moderasi/proyek", peran: koordinator},
		{nama: "detail proyek", method: http.MethodGet, path: "/api/v1/proyek/PRJ-000001", peran: semua},
		{nama: "ubah proyek", method: http.MethodPatch, path: "/api/v1/proyek/PRJ-000006",
			body: map[string]any{"deskripsi": "Deskripsi baru proyek untuk uji matriks otorisasi."},
			siap: func(e *env, peran, tok string) string {
				if peran == models.RoleMitra {
					return "/api/v1/proyek/" + e.siapkanDraf(tok)
				}
				return "/api/v1/proyek/PRJ-000006"
			}, peran: map[string]int{models.RoleMitra: 200, models.RoleKoordinator: 200}},
		{nama: "ajukan proyek", method: http.MethodPost, path: "/api/v1/proyek/PRJ-000006/ajukan",
			siap: func(e *env, peran, tok string) string {
				return "/api/v1/proyek/" + e.siapkanDraf(tok) + "/ajukan"
			}, peran: map[string]int{models.RoleMitra: 200}},
		{nama: "tutup proyek", method: http.MethodPost, path: "/api/v1/proyek/PRJ-000001/tutup", peran: map[string]int{models.RoleMitra: 200}},
		{nama: "terbitkan proyek", method: http.MethodPost, path: "/api/v1/proyek/PRJ-000005/terbitkan", peran: koordinator},
		{nama: "tolak proyek", method: http.MethodPost, path: "/api/v1/proyek/PRJ-000005/tolak",
			body: map[string]string{"alasan": "alasan penolakan untuk uji otorisasi"}, peran: koordinator},
		{nama: "tugaskan kelompok", method: http.MethodPost, path: "/api/v1/penugasan",
			body: map[string]string{"kode_kelompok": "KLP-01", "kode_proyek": "PRJ-000001"}, peran: map[string]int{models.RoleKoordinator: 201}},
		{nama: "penugasan massal", method: http.MethodPost, path: "/api/v1/penugasan/massal",
			csv: "kode_kelompok,kode_proyek\nKLP-01,PRJ-000001\n", peran: map[string]int{models.RoleKoordinator: 201}},
		{nama: "umumkan penugasan", method: http.MethodPost, path: "/api/v1/penugasan/umumkan", peran: koordinator},
		{nama: "daftar penugasan", method: http.MethodGet, path: "/api/v1/penugasan",
			peran: map[string]int{models.RoleKoordinator: 200, models.RoleDosen: 200}},
		{nama: "pindah penugasan", method: http.MethodPost, path: "/api/v1/penugasan/1/pindah",
			body: map[string]string{"kode_proyek": "PRJ-000002", "alasan": "pindah untuk uji matriks otorisasi"},
			siap: func(e *env, peran, tok string) string {
				id := e.siapkanPenugasan("KLP-01", "PRJ-000001")
				return fmt.Sprintf("/api/v1/penugasan/%d/pindah", id)
			}, peran: koordinator},
		{nama: "batal penugasan", method: http.MethodPost, path: "/api/v1/penugasan/1/batal",
			body: map[string]string{"alasan": "batal untuk uji matriks otorisasi"},
			siap: func(e *env, peran, tok string) string {
				id := e.siapkanPenugasan("KLP-01", "PRJ-000001")
				return fmt.Sprintf("/api/v1/penugasan/%d/batal", id)
			}, peran: koordinator},
		{nama: "riwayat penugasan", method: http.MethodGet, path: "/api/v1/penugasan/1/riwayat",
			siap: func(e *env, peran, tok string) string {
				id := e.siapkanPenugasan("KLP-01", "PRJ-000001")
				return fmt.Sprintf("/api/v1/penugasan/%d/riwayat", id)
			}, peran: koordinator},
		{nama: "semua riwayat", method: http.MethodGet, path: "/api/v1/riwayat-penugasan", peran: koordinator},
		{nama: "penugasan kelompok saya", method: http.MethodGet, path: "/api/v1/kelompok-saya/penugasan",
			siap: func(e *env, peran, tok string) string {
				e.siapkanPenugasan("KLP-01", "PRJ-000001")
				e.siapkanPengumuman()
				return "/api/v1/kelompok-saya/penugasan"
			}, peran: map[string]int{models.RoleMahasiswa: 200}},
		{nama: "kelompok pada proyek", method: http.MethodGet, path: "/api/v1/proyek/PRJ-000001/kelompok",
			siap: func(e *env, peran, tok string) string {
				e.siapkanPenugasan("KLP-01", "PRJ-000001")
				e.siapkanPengumuman()
				return "/api/v1/proyek/PRJ-000001/kelompok"
			}, peran: map[string]int{models.RoleMitra: 200, models.RoleKoordinator: 200}},
		{nama: "rekap kelompok belum ditugaskan", method: http.MethodGet, path: "/api/v1/rekap/kelompok-belum-ditugaskan", peran: koordinator},
		{nama: "rekap proyek bersisa", method: http.MethodGet, path: "/api/v1/rekap/proyek-bersisa", peran: koordinator},
		{nama: "ekspor penugasan", method: http.MethodGet, path: "/api/v1/ekspor/penugasan.csv", mentah: true, peran: koordinator},
	}
}

func TestAC9MatriksOtorisasi(t *testing.T) {
	e := setup(t)
	peran := []string{models.RoleMahasiswa, models.RoleDosen, models.RoleMitra, models.RoleKoordinator}
	for _, u := range matriksOtorisasi() {
		u := u
		t.Run(u.nama, func(t *testing.T) {
			for _, p := range peran {
				p := p
				t.Run(p, func(t *testing.T) {
					tx := e.db.Begin()
					if tx.Error != nil {
						t.Fatal(tx.Error)
					}
					defer tx.Rollback()
					sub := &env{t: t, db: tx, app: New(tx, Options{JWTSecret: secret, InitialPassword: "awal-123", DisableLog: true})}
					tok := sub.token(penggunaPeran(p))
					path := u.path
					ingin, boleh := u.peran[p]
					if boleh && u.siap != nil {
						path = u.siap(sub, p, tok)
					}
					got := u.kirim(sub, path, tok)
					if boleh {
						if got.Status != ingin || (!got.Success && !u.mentah) {
							t.Fatalf("%s %s sebagai %s: ingin %d sukses, dapat %d %s: %s", u.method, path, p, ingin, got.Status, got.Error.Code, got.Message)
						}
						return
					}
					if got.Status != 403 && got.Status != 404 {
						t.Fatalf("%s %s sebagai %s: ingin 403/404, dapat %d %s: %s", u.method, path, p, got.Status, got.Error.Code, got.Message)
					}
				})
			}
		})
	}
}

func TestAC9TanpaToken(t *testing.T) {
	e := setup(t)
	for _, u := range matriksOtorisasi() {
		u := u
		t.Run(u.nama, func(t *testing.T) {
			expect(t, u.kirim(e, u.path, ""), 401, "TOKEN_TIDAK_VALID")
		})
	}
}

func TestAC9OtorisasiObjek(t *testing.T) {
	e := setup(t)
	mhs, dsn, mitraA, mitraB, koor := e.token("5099000001"), e.token("DSN-001"), e.token("MTR-001"), e.token("MTR-002"), e.token("koordinator")
	kasus := []struct {
		nama, method, path, tok, kode string
		body                          any
		status                        int
	}{
		{"detail draf pemilik mitra", http.MethodGet, "/api/v1/proyek/PRJ-000006", mitraB, "", nil, 200},
		{"detail draf koordinator", http.MethodGet, "/api/v1/proyek/PRJ-000006", koor, "", nil, 200},
		{"detail draf mitra lain", http.MethodGet, "/api/v1/proyek/PRJ-000006", mitraA, "PROYEK_TIDAK_DITEMUKAN", nil, 404},
		{"detail draf dosen", http.MethodGet, "/api/v1/proyek/PRJ-000006", dsn, "PROYEK_TIDAK_DITEMUKAN", nil, 404},
		{"detail draf mahasiswa", http.MethodGet, "/api/v1/proyek/PRJ-000006", mhs, "PROYEK_TIDAK_DITEMUKAN", nil, 404},
		{"ubah draf mitra lain", http.MethodPatch, "/api/v1/proyek/PRJ-000006", mitraA, "PROYEK_TIDAK_DITEMUKAN",
			map[string]any{"deskripsi": "Deskripsi baru proyek untuk uji otorisasi objek."}, 404},
		{"ajukan draf mitra lain", http.MethodPost, "/api/v1/proyek/PRJ-000006/ajukan", mitraA, "PROYEK_TIDAK_DITEMUKAN", nil, 404},
		{"tutup proyek mitra lain", http.MethodPost, "/api/v1/proyek/PRJ-000001/tutup", mitraB, "PROYEK_TIDAK_DITEMUKAN", nil, 404},
		{"kelompok proyek mitra lain", http.MethodGet, "/api/v1/proyek/PRJ-000003/kelompok", mitraA, "PROYEK_TIDAK_DITEMUKAN", nil, 404},
	}
	for _, k := range kasus {
		k := k
		t.Run(k.nama, func(t *testing.T) {
			var got envelope
			if k.method == http.MethodGet {
				got = e.req(k.method, k.path, k.tok, nil, "")
			} else {
				got = e.json(k.method, k.path, k.tok, k.body)
			}
			if got.Status != k.status {
				t.Fatalf("%s %s: ingin %d, dapat %d %s: %s", k.method, k.path, k.status, got.Status, got.Error.Code, got.Message)
			}
			if k.kode != "" && got.Error.Code != k.kode {
				t.Fatalf("%s %s: ingin kode %s, dapat %s", k.method, k.path, k.kode, got.Error.Code)
			}
		})
	}
}

func TestAC10Ekspor(t *testing.T) {
	e := setup(t)
	koor := e.token("koordinator")
	e.siapkanPenugasan("KLP-01", "PRJ-000001")
	b := e.siapkanPenugasan("KLP-02", "PRJ-000003")
	e.siapkanPengumuman()
	e.siapkanPenugasan("KLP-03", "PRJ-000002")
	r := e.json("POST", fmt.Sprintf("/api/v1/penugasan/%d/batal", b), koor, map[string]string{"alasan": "dibatalkan untuk tes"})
	if r.Status != 200 {
		t.Fatalf("batal: %+v %s", r, r.Data)
	}
	e.cekInvarian(map[string]int64{"tugaskan": 3, "umumkan": 2, "batal": 1})
	r = e.req("GET", "/api/v1/ekspor/penugasan.csv", koor, nil, "")
	if got := string(r.Data); got != "kode_kelompok,kode_proyek\nKLP-01,PRJ-000001\nKLP-03,PRJ-000002\n" {
		t.Fatalf("ekspor: %q", got)
	}
	if strings.Contains(string(r.Data), "KLP-02") || strings.Contains(string(r.Data), "PRJ-000003") {
		t.Fatalf("ekspor tidak boleh memuat penugasan dibatalkan: %q", r.Data)
	}
	rekap := decode[[]models.Kelompok](t, e.req("GET", "/api/v1/rekap/kelompok-belum-ditugaskan", koor, nil, ""))
	if len(rekap) != 2 {
		t.Fatalf("ingin 2 kelompok belum ditugaskan, dapat %d", len(rekap))
	}
}

func TestOtorisasiDanAlurProyek(t *testing.T) {
	e := setup(t)
	mhs, dsn, mitraA, mitraB, koor := e.token("5099000001"), e.token("DSN-001"), e.token("MTR-001"), e.token("MTR-002"), e.token("koordinator")
	expect(t, e.json("POST", "/api/v1/penugasan", mhs, map[string]string{}), 403, "AKSES_DITOLAK")
	expect(t, e.req("GET", "/api/v1/rekap/proyek-bersisa", mitraA, nil, ""), 403, "AKSES_DITOLAK")
	expect(t, e.json("POST", "/api/v1/proyek", mitraA, map[string]any{"judul": "abc"}), 422, "VALIDASI_GAGAL")

	// Kuota 1–3 (data client): di luar rentang ditolak API dan DB CHECK; tanpa kuota tersimpan dengan kuota 1.
	expect(t, e.json("POST", "/api/v1/proyek", mitraA, map[string]any{"judul": "Aplikasi Inventaris", "deskripsi": "Pencatatan inventaris barang kantor.", "teknologi": []string{"Go"}, "kuota_kelompok": 4}), 422, "VALIDASI_GAGAL")
	if err := e.db.Exec(`INSERT INTO proyek (kode_mitra, judul, deskripsi, teknologi, kuota_kelompok) VALUES ('MTR-001', 'Uji Kuota Empat', 'Deskripsi minimal dua puluh karakter untuk uji check.', '{go}', 4)`).Error; err == nil {
		t.Fatal("INSERT langsung ke DB dengan kuota_kelompok = 4 harus ditolak CHECK")
	}

	r := e.json("POST", "/api/v1/proyek", mitraA, map[string]any{"judul": "Aplikasi Inventaris", "deskripsi": "Pencatatan inventaris barang kantor.", "teknologi": []string{"Go"}})
	if r.Status != 201 {
		t.Fatalf("buat proyek tanpa kuota: %+v %s", r, r.Data)
	}
	created := decode[models.Proyek](t, r)
	if created.KuotaKelompok != 1 {
		t.Fatalf("kuota bawaan ingin 1, dapat %d", created.KuotaKelompok)
	}
	kode := created.KodeProyek

	expect(t, e.json("PATCH", "/api/v1/proyek/"+kode, mitraA, map[string]any{"kuota_kelompok": 4}), 422, "VALIDASI_GAGAL")
	expect(t, e.json("PATCH", "/api/v1/proyek/"+kode, mitraB, map[string]any{"judul": "Ubah Oleh Mitra Lain"}), 404, "PROYEK_TIDAK_DITEMUKAN")
	expect(t, e.json("POST", "/api/v1/proyek/"+kode+"/ajukan", mitraB, nil), 404, "PROYEK_TIDAK_DITEMUKAN")
	expect(t, e.json("POST", "/api/v1/proyek/"+kode+"/terbitkan", koor, nil), 409, "STATUS_TIDAK_SESUAI")

	// T02: diajukan → tolak (revisi) → cek alasan di detail & proyek-saya & tidak di katalog → PATCH → ajukan → terbitkan.
	if r := e.json("POST", "/api/v1/proyek/"+kode+"/ajukan", mitraA, nil); r.Status != 200 || decode[models.Proyek](t, r).Status != "diajukan" {
		t.Fatalf("ajukan: %+v", r)
	}
	expect(t, e.json("PATCH", "/api/v1/proyek/"+kode, mitraA, map[string]any{"judul": "Tidak Boleh Ubah"}), 409, "PROYEK_TIDAK_DAPAT_DIUBAH")
	expect(t, e.json("POST", "/api/v1/proyek/"+kode+"/tolak", koor, map[string]string{}), 422, "VALIDASI_GAGAL")
	expect(t, e.json("POST", "/api/v1/proyek/"+kode+"/tolak", koor, map[string]string{"alasan": "x"}), 422, "VALIDASI_GAGAL")

	tolakRes := e.json("POST", "/api/v1/proyek/"+kode+"/tolak", koor, map[string]string{"alasan": "deskripsi kurang rinci"})
	if tolakRes.Status != 200 || decode[models.Proyek](t, tolakRes).Status != "ditolak" {
		t.Fatalf("tolak: %+v", tolakRes)
	}
	// Detail dan Proyek saya memuat alasan_penolakan; katalog tidak memuat proyek ditolak.
	det := decode[models.Proyek](t, e.req("GET", "/api/v1/proyek/"+kode, mitraA, nil, ""))
	if det.AlasanPenolakan == nil || *det.AlasanPenolakan != "deskripsi kurang rinci" {
		t.Fatalf("detail mitra harus memuat alasan_penolakan: %+v", det)
	}
	mine := decode[[]models.Proyek](t, e.req("GET", "/api/v1/proyek-saya", mitraA, nil, ""))
	foundMine := false
	for _, p := range mine {
		if p.KodeProyek == kode {
			foundMine = true
			if p.AlasanPenolakan == nil || *p.AlasanPenolakan != "deskripsi kurang rinci" {
				t.Fatalf("proyek-saya harus memuat alasan_penolakan: %+v", p)
			}
		}
	}
	if !foundMine {
		t.Fatalf("proyek %s tidak ditemukan di /proyek-saya", kode)
	}
	if kat := e.req("GET", "/api/v1/proyek?q=Inventaris", mhs, nil, ""); kat.Meta.Pagination.Total != 0 {
		t.Fatalf("proyek ditolak tidak boleh muncul di katalog, dapat %d", kat.Meta.Pagination.Total)
	}
	expect(t, e.json("PATCH", "/api/v1/proyek/"+kode, mitraB, map[string]any{"deskripsi": "Pencatatan inventaris barang kantor beserta laporan."}), 404, "PROYEK_TIDAK_DITEMUKAN")
	expect(t, e.json("POST", "/api/v1/proyek/"+kode+"/ajukan", mitraB, nil), 404, "PROYEK_TIDAK_DITEMUKAN")

	if r := e.json("PATCH", "/api/v1/proyek/"+kode, mitraA, map[string]any{"deskripsi": "Pencatatan inventaris barang kantor beserta laporan."}); r.Status != 200 {
		t.Fatalf("revisi setelah ditolak: %+v", r)
	}
	if r := e.json("POST", "/api/v1/proyek/"+kode+"/ajukan", mitraA, nil); r.Status != 200 || decode[models.Proyek](t, r).Status != "diajukan" {
		t.Fatalf("ajukan ulang: %+v", r)
	}
	terbitRes := e.json("POST", "/api/v1/proyek/"+kode+"/terbitkan", koor, nil)
	if terbitRes.Status != 200 {
		t.Fatalf("terbitkan setelah revisi: %+v", terbitRes)
	}
	terbit := decode[models.Proyek](t, terbitRes)
	if terbit.Status != "terbit" || terbit.AlasanPenolakan != nil {
		t.Fatalf("setelah terbit status harus terbit dan alasan kosong: %+v", terbit)
	}

	// Penugasan pada proyek berkuota 1 → penuh; kelompok lain → 409 KUOTA_HABIS; tutup saat bertugas aktif → 409 PROYEK_MASIH_DITUGASKAN.
	e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": "KLP-01", "kode_proyek": kode})
	if n, st := e.terpakai(kode); n != 1 || st != "penuh" {
		t.Fatalf("ingin terpakai 1 penuh, dapat %d %s", n, st)
	}
	e.cekInvarian(map[string]int64{"tugaskan": 1})
	expect(t, e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": "KLP-02", "kode_proyek": kode}), 409, "KUOTA_HABIS")
	e.cekInvarian(map[string]int64{"tugaskan": 1})
	expect(t, e.json("PATCH", "/api/v1/proyek/"+kode, koor, map[string]any{"judul": "Judul Baru Proyek"}), 409, "PROYEK_TIDAK_DAPAT_DIUBAH")
	expect(t, e.json("POST", "/api/v1/proyek/"+kode+"/tutup", mitraA, nil), 409, "PROYEK_MASIH_DITUGASKAN")

	// T03: penutupan proyek tanpa penugasan aktif, otorisasi, tutup dua kali, hilang dari katalog, tak bisa ditugaskan/diubah.
	expect(t, e.json("POST", "/api/v1/proyek/PRJ-000001/tutup", mitraB, nil), 404, "PROYEK_TIDAK_DITEMUKAN")
	expect(t, e.json("POST", "/api/v1/proyek/PRJ-000001/tutup", koor, nil), 403, "AKSES_DITOLAK")
	expect(t, e.json("POST", "/api/v1/proyek/PRJ-000001/tutup", mhs, nil), 403, "AKSES_DITOLAK")
	expect(t, e.json("POST", "/api/v1/proyek/PRJ-000001/tutup", dsn, nil), 403, "AKSES_DITOLAK")

	tutupRes := e.json("POST", "/api/v1/proyek/PRJ-000001/tutup", mitraA, nil)
	if tutupRes.Status != 200 || decode[models.Proyek](t, tutupRes).Status != "ditutup" {
		t.Fatalf("tutup proyek terbit tanpa penugasan: %+v", tutupRes)
	}
	expect(t, e.json("POST", "/api/v1/proyek/PRJ-000001/tutup", mitraA, nil), 409, "STATUS_TIDAK_SESUAI")
	if kat := e.req("GET", "/api/v1/proyek?q=Puskesmas", mhs, nil, ""); kat.Meta.Pagination.Total != 0 {
		t.Fatalf("proyek ditutup tidak boleh muncul di katalog, dapat %d", kat.Meta.Pagination.Total)
	}
	expect(t, e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": "KLP-02", "kode_proyek": "PRJ-000001"}), 409, "PROYEK_BELUM_TERBIT")
	expect(t, e.json("PATCH", "/api/v1/proyek/PRJ-000001", koor, map[string]any{"deskripsi": "Deskripsi baru yang tidak boleh disimpan pada proyek ditutup."}), 409, "PROYEK_TIDAK_DAPAT_DIUBAH")
}

func TestImporIdempoten(t *testing.T) {
	e := setup(t)
	koor, mhs := e.token("koordinator"), e.token("5099000003")
	csv := "kode_mitra,nama,kontak_email\nMTR-009,PT Baru,baru@contoh.example\nMTR-010,PT Salah,bukan-email\n"
	r := e.csv("/api/v1/impor/mitra", koor, csv)
	lap := decode[impor.Report](t, r)
	if lap.Berhasil != 1 || len(lap.Gagal) != 1 || lap.Gagal[0].Line != 3 {
		t.Fatalf("laporan impor: %+v", lap)
	}
	// Baris salah dilaporkan per baris (baris lain tetap diproses), bukan crash.
	if lap.Gagal[0].Reason == "" {
		t.Fatalf("alasan gagal harus terisi: %+v", lap.Gagal[0])
	}

	// Impor ulang berkas sama: jumlah baris tetap (idempoten).
	var nMitra int64
	e.db.Model(&models.Mitra{}).Count(&nMitra)
	r2 := e.csv("/api/v1/impor/mitra", koor, csv)
	lap2 := decode[impor.Report](t, r2)
	var nMitra2 int64
	e.db.Model(&models.Mitra{}).Count(&nMitra2)
	if nMitra2 != nMitra || lap2.Berhasil != 1 || len(lap2.Gagal) != 1 {
		t.Fatalf("impor ulang sama harus idempoten: sebelum=%d sesudah=%d lap=%+v", nMitra, nMitra2, lap2)
	}

	// Impor ulang dengan nama diubah: nama baru tersimpan.
	e.csv("/api/v1/impor/mitra", koor, strings.Replace(csv, "PT Baru", "PT Baru Sekali", 1))
	var m models.Mitra
	e.db.Take(&m, "kode_mitra = 'MTR-009'")
	if m.Nama != "PT Baru Sekali" {
		t.Fatalf("impor ulang harus memperbarui: %+v", m)
	}

	// NRP berpindah kelompok → kode_kelompok diperbarui, tidak ada baris ganda.
	r = e.csv("/api/v1/impor/anggota", koor, "kode_kelompok,nrp,nama,angkatan\nKLP-02,5099000001,Andi Pratama,2023\n")
	if decode[impor.Report](t, r).Berhasil != 1 {
		t.Fatalf("impor anggota: %s", r.Data)
	}
	var kk string
	e.db.Table("anggota_kelompok").Select("kode_kelompok").Where("nrp = '5099000001'").Take(&kk)
	if kk != "KLP-02" {
		t.Fatalf("NRP sama harus pindah kelompok, dapat %s", kk)
	}
	var nAnggota int64
	e.db.Table("anggota_kelompok").Where("nrp = '5099000001'").Count(&nAnggota)
	if nAnggota != 1 {
		t.Fatalf("NRP pindah kelompok tidak boleh membuat baris ganda, ada %d", nAnggota)
	}
	// Impor ulang berkas anggota yang sama: jumlah baris tetap.
	rAnggota2 := e.csv("/api/v1/impor/anggota", koor, "kode_kelompok,nrp,nama,angkatan\nKLP-02,5099000001,Andi Pratama,2023\n")
	lapA2 := decode[impor.Report](t, rAnggota2)
	var nAnggota2 int64
	e.db.Table("anggota_kelompok").Where("nrp = '5099000001'").Count(&nAnggota2)
	if nAnggota2 != 1 || lapA2.Berhasil != 1 || len(lapA2.Gagal) != 0 {
		t.Fatalf("impor anggota ulang harus idempoten: count=%d lap=%+v", nAnggota2, lapA2)
	}

	// Konflik peran → baris dilaporkan, bukan crash.
	// NRP 5099000001 sudah akun mahasiswa; coba impor sebagai pembimbing (peran dosen) via kelompok.
	konflik := e.csv("/api/v1/impor/kelompok", koor, "kode_kelompok,nama,pembimbing\nKLP-X,Kelompok X,5099000001\n")
	lapK := decode[impor.Report](t, konflik)
	if lapK.Berhasil != 0 || len(lapK.Gagal) != 1 || !strings.Contains(lapK.Gagal[0].Reason, "sudah dipakai peran lain") {
		t.Fatalf("konflik peran harus dilaporkan: %+v", lapK)
	}
	// Konflik sebaliknya: username mitra dicoba dipakai sebagai NRP mahasiswa.
	konflik2 := e.csv("/api/v1/impor/anggota", koor, "kode_kelompok,nrp,nama\nKLP-01,MTR-001,Nama Bentrok\n")
	lapK2 := decode[impor.Report](t, konflik2)
	if lapK2.Berhasil != 0 || len(lapK2.Gagal) != 1 || !strings.Contains(lapK2.Gagal[0].Reason, "sudah dipakai peran lain") {
		t.Fatalf("konflik peran mitra->mahasiswa harus dilaporkan: %+v", lapK2)
	}

	// T04: endpoint M3-12 sudah dikeluarkan dari ruang lingkup dan harus 404.
	if got := e.json("PUT", "/api/v1/kelompok-saya/preferensi", mhs, map[string][]string{"kode_proyek": {"PRJ-000003"}}); got.Status != 404 {
		t.Fatalf("PUT preferensi ingin 404, dapat %d", got.Status)
	}
	if got := e.req("GET", "/api/v1/rekap/preferensi", koor, nil, ""); got.Status != 404 {
		t.Fatalf("GET rekap preferensi ingin 404, dapat %d", got.Status)
	}
}

func TestT4JumlahQueryKatalog(t *testing.T) {
	e := setup(t)
	mhs := e.token("5099000001")
	for _, limit := range []int{10, 100} {
		r := e.req("GET", fmt.Sprintf("/api/v1/proyek?limit=%d", limit), mhs, nil, "")
		if r.Status != 200 {
			t.Fatalf("limit=%d: status %d", limit, r.Status)
		}
		if r.queries != "1" && r.queries != "2" {
			t.Fatalf("limit=%d: ingin X-Query-Count <= 2, dapat %q", limit, r.queries)
		}
	}
}

func TestTanpaSeedTidakAdaAkunDemo(t *testing.T) {
	setup(t)
	name := "kapro_tanpa_seed"
	sharedDB.Exec("DROP DATABASE IF EXISTS " + name)
	if err := sharedDB.Exec("CREATE DATABASE " + name).Error; err != nil {
		t.Fatal(err)
	}
	freshURL, _ := url.Parse(os.Getenv("TEST_DATABASE_URL"))
	freshURL.Path = "/" + name
	fresh, err := database.Open(freshURL.String())
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(fresh, db.Migrations, false); err != nil {
		t.Fatal(err)
	}
	var users int64
	fresh.Model(&models.Pengguna{}).Count(&users)
	if users != 0 {
		t.Fatalf("tanpa SEED_DATA tidak boleh ada akun, ada %d", users)
	}
	if err := auth.EnsureKoordinator(fresh, "kata-sandi-panjang-sekali"); err != nil {
		t.Fatal(err)
	}
	if err := auth.EnsureKoordinator(fresh, "kata-sandi-lain-sekali"); err != nil {
		t.Fatal(err)
	}
	app := New(fresh, Options{JWTSecret: secret, InitialPassword: "awal-123", DisableLog: true})
	e := &env{t: t, app: app, db: fresh}
	if r := e.json("POST", "/api/v1/auth/login", "", map[string]string{"username": "koordinator", "password": "kata-sandi-panjang-sekali"}); r.Status != 200 {
		t.Fatalf("login koordinator dari env: %+v", r)
	}
	expect(t, e.json("POST", "/api/v1/auth/login", "", map[string]string{"username": "koordinator", "password": "rahasia123"}), 401, "KREDENSIAL_SALAH")
}

// Data client (docs/bruno/contoh = data-seed/ berkas bersama + modul-3) harus masuk utuh lewat API impor,
// lalu modul-3/penugasan_massal.csv menugaskan 9 kelompok sekaligus.
func TestImporDataClient(t *testing.T) {
	e := setup(t)
	koor := e.token("koordinator")
	for _, jenis := range []struct {
		nama, berkas string
		baris        int
	}{{"dosen", "dosen", 8}, {"mitra", "mitra", 12}, {"kelompok", "kelompok", 9}, {"anggota", "anggota", 41}, {"proyek", "proyek", 18}} {
		data, err := os.ReadFile("../../docs/bruno/contoh/" + jenis.berkas + ".csv")
		if err != nil {
			t.Fatal(err)
		}
		for ulang := 0; ulang < 2; ulang++ {
			lap := decode[impor.Report](t, e.csv("/api/v1/impor/"+jenis.nama, koor, string(data)))
			if lap.Diproses != jenis.baris || lap.Berhasil != jenis.baris || len(lap.Gagal) != 0 {
				t.Fatalf("impor %s (ulang %d): %+v", jenis.nama, ulang, lap)
			}
		}
	}
	var dosen models.Pengguna
	e.db.Take(&dosen, "username = 'RWS'")
	if dosen.Peran != "dosen" || !strings.HasPrefix(dosen.Nama, "Dr. Ratna Widyasari") {
		t.Fatalf("nama dosen dari dosen.csv: %+v", dosen)
	}
	var p models.Proyek
	e.db.Take(&p, "kode_proyek = 'PRJ-2026-1-002'")
	if p.Status != "terbit" || p.KuotaKelompok != 2 || len(p.Teknologi) != 3 {
		t.Fatalf("proyek client: %+v", p)
	}

	salah, _ := os.ReadFile("../../docs/bruno/contoh/penugasan-salah.csv")
	r := e.csv("/api/v1/penugasan/massal", koor, string(salah))
	if r.Status != 422 || len(r.Error.Rows) != 2 {
		t.Fatalf("massal salah: %+v", r)
	}
	e.cekInvarian(map[string]int64{})

	massal, _ := os.ReadFile("../../docs/bruno/contoh/penugasan.csv")
	r = e.csv("/api/v1/penugasan/massal", koor, string(massal))
	if r.Status != 201 || decode[struct{ Jumlah int }](t, r).Jumlah != 9 {
		t.Fatalf("massal client: %+v %s", r, r.Data)
	}
	e.cekInvarian(map[string]int64{"tugaskan": 9})
	if n, st := e.terpakai("PRJ-2026-1-002"); n != 1 || st != "terbit" {
		t.Fatalf("PRJ-2026-1-002 kuota 2 harus terbit dengan sisa 1, dapat %d/%s", n, st)
	}
	if n, st := e.terpakai("PRJ-2026-1-001"); n != 1 || st != "penuh" {
		t.Fatalf("PRJ-2026-1-001 kuota 1 harus penuh, dapat %d/%s", n, st)
	}

	// Proyek kuota 1 yang sudah penuh menolak kelompok lain (aturan 3 modul 3).
	expect(t, e.json("POST", "/api/v1/penugasan", koor, map[string]string{"kode_kelompok": "KLP-01", "kode_proyek": "PRJ-2026-1-001"}), 409, "KUOTA_HABIS")
	// Impor ulang proyek tidak boleh menurunkan kuota di bawah penugasan aktif.
	lap := decode[impor.Report](t, e.csv("/api/v1/impor/proyek", koor, "kode_proyek,kode_mitra,judul,deskripsi,teknologi,kuota_kelompok\nPRJ-2026-1-001,MTR-002,Judul Proyek Diubah,Deskripsi proyek yang cukup panjang.,go,1\n"))
	if lap.Berhasil != 0 || len(lap.Gagal) != 1 {
		t.Fatalf("impor proyek milik mitra lain harus ditolak per baris: %+v", lap)
	}
}

func TestCORSSemuaOrigin(t *testing.T) {
	e := setup(t)
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/kelompok-saya/penugasan", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Access-Control-Request-Headers", "authorization")
	res, err := e.app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Header.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("Access-Control-Allow-Origin = %q, mau *", got)
	}
}
