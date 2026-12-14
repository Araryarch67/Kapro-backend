# KaPro Backend — Katalog Proyek Mitra dan Penugasan Kelompok

Backend Modul 3-A MyIF Capstone (tim 3-A, jalur tantangan **T4 Performa**).
Go + [Fiber v2](https://gofiber.io) + [GORM](https://gorm.io) (driver pgx) + [Neon](https://neon.tech) (PostgreSQL).

- URL publik (VPS): `http://77.216.195.90:8105`
- Health check: `GET /healthz` · OpenAPI: `GET /openapi.yaml`

## Arsitektur

Monolit modular: satu aplikasi, tiap fitur di folder sendiri, komponen umum di `shared/`.

```
cmd/
  server/            main: baca env, buka DB, jalankan migrasi, start Fiber
  seedgen/           pembangkit data uji besar T4 (benih tetap)
  performa/          runner ukur T4 (EXPLAIN sebelum/sesudah + OFFSET vs keyset)
api/openapi.yaml     kontrak API (disematkan ke biner, GET /openapi.yaml)
db/migrations/       skrip SQL berurutan (001 skema, 002 indeks katalog, 003 tanggal terbit, 004 kuota=1, 005 hapus tabel lama, 006 kuota 1–3 sesuai data client, 900 seed data client)
docs/bruno/          koleksi Bruno untuk mencoba semua endpoint
loadtest/            skrip k6 uji beban katalog
internal/
  app/               rakit Fiber: middleware global, /healthz, daftarkan modul di /api/v1
  config/            variabel lingkungan
  database/          koneksi GORM, migrasi, penghitung query (X-Query-Count)
  middleware/        JWT (Auth), RequireRole, CurrentUser, QueryCounter
  models/            entitas tabel yang dipakai bersama
  modules/           satu folder per fitur
    auth/            M3 BASE-01  login + JWT
    proyek/          M3-02..04   proyek mitra, moderasi, katalog (keyset)
    penugasan/       M3-05..10   tugaskan, pindah, batal, massal, umumkan, riwayat
    impor/           M3-01       impor CSV dosen/mitra/kelompok/anggota/proyek
    rekap/           M3-11       rekap + ekspor CSV
  shared/            komponen reusable
    response/        envelope JSON + error.go (ErrorHandler, AppError → status + kode)
    pagination/      cursor keyset + meta paginasi
    csvreader/       baca & validasi unggahan CSV
    token/           terbit/verifikasi JWT
    validate/        helper validasi (panjang, alasan, wajib)
```

Setiap modul berisi `dto.go` (request/response), `errors.go` (kode galat), `service.go` (aturan bisnis + transaksi),
`handler.go` (HTTP), dan `routes.go` (`Register(router, db)`). Menambah fitur = menambah folder modul lalu satu baris di
`internal/app/app.go`.

## Format respons

```json
{ "success": true, "status": 200, "message": "Katalog proyek", "data": [ ... ],
  "meta": { "pagination": { "limit": 20, "total": 8123, "next_cursor": "eyJ1Ijoi..." } } }
```

```json
{ "success": false, "status": 409, "message": "kuota proyek sudah habis", "error": { "code": "KUOTA_HABIS" } }
```

Validasi gagal → `422` dengan `error.fields` (per kolom) atau `error.rows` (baris CSV). Semua endpoint di bawah `/api/v1`.

## Menjalankan

1. Salin `.env.example` menjadi `.env` di akar repo, lalu isi:
   - `DATABASE_URL`: connection string **Neon** (`postgresql://...@ep-...-pooler.<region>.aws.neon.tech/<db>?sslmode=require`).
   - `DATABASE_URL_UNPOOLED` (opsional, disarankan bila `DATABASE_URL` memakai `-pooler`): endpoint direct Neon untuk migrasi (`pg_advisory_lock`).
2. Jalankan:

```bash
docker compose up -d --build --wait
curl http://127.0.0.1:8105/healthz
```

Compose hanya menjalankan service `app` (hanya bind `APP_PORT`, tanpa container Postgres self-hosted).

Migrasi (`db/migrations/*.sql`) dijalankan **otomatis oleh aplikasi** saat start dan dicatat di tabel `schema_migrations`,
sehingga cara yang sama berlaku untuk Neon dan Postgres lokal. Perubahan skema = berkas bernomor baru, jangan menyunting
yang lama.

Tanpa Docker: `DATABASE_URL=... JWT_SECRET=... go run ./cmd/server`.

### Data demo dan akun koordinator

| Lingkungan | `.env` |
|---|---|
| Laptop / lokal | `SEED_DATA=true` → akun demo di bawah ikut dibuat |
| Server publik / Neon | `SEED_DATA=false` dan `KOORDINATOR_PASSWORD=<minimal 12 karakter>` → hanya akun `koordinator` yang dibuat, data lain lewat impor CSV |

`PASSWORD_AWAL` (minimal 8 karakter) wajib diisi; aplikasi menolak start bila kosong.

### Akun demo (`SEED_DATA=true`, fiktif, kata sandi `rahasia123`)

`900_seed.sql` berisi data client (`data-seed/`, periode 2026-1): berkas bersama + `modul-3`. Isinya 8 dosen, 12 mitra,
9 kelompok (`CP-2026-1-01` … `09`), 41 anggota, 42 akun mahasiswa (satu belum berkelompok: `5025229205`), dan 18 proyek
terbit `PRJ-2026-1-001` … `018` berkuota 1–3. Penugasan sengaja kosong; unggah `docs/bruno/contoh/penugasan.csv`
(= `modul-3/penugasan_massal.csv`) untuk menugaskan kelompok 01–09 ke proyek 001–009.

| Peran | Username |
|---|---|
| koordinator | `koordinator` |
| mitra | `MTR-001` … `MTR-012` |
| dosen | `RWS`, `HPR`, `ANK`, `BSW`, `FAR`, … (lihat `docs/bruno/contoh/dosen.csv`) |
| mahasiswa | NRP di `docs/bruno/contoh/anggota.csv`, mis. `5025239233` (CP-2026-1-01) |

Fixture tes otomatis terpisah di `internal/app/testdata/seed.sql` agar tes tidak bergantung pada data demo.

Akun hasil impor CSV memakai kata sandi awal `PASSWORD_AWAL`. Jangan pernah memakai `SEED_DATA=true` di server publik.

## Impor CSV (M3-01)

`POST /api/v1/impor/{dosen|mitra|kelompok|anggota|proyek}` (multipart, field `berkas`, maks. 5 MB), urutkan seperti tabel:

| Jenis | Header |
|---|---|
| dosen | `kode_dosen,nama[,email]` |
| mitra | `kode_mitra,nama,kontak_email` |
| kelompok | `kode_kelompok,nama,pembimbing` |
| anggota | `kode_kelompok,nrp,nama[,angkatan]` (angkatan kosong → diturunkan dari NRP) |
| proyek | `kode_proyek,kode_mitra,judul,deskripsi,teknologi[,kuota_kelompok]` (teknologi dipisah `;`, kuota 1–3; proyek langsung terbit) |

Impor **idempoten**: mengunggah ulang berkas dengan kode/NRP yang sama **memperbarui** data lama (nama, email,
pembimbing, kelompok anggota) tanpa membuat duplikat; akun yang sudah ada tidak di-reset kata sandinya. Baris salah
dilaporkan di `data.gagal`, baris lain tetap tersimpan. Penugasan massal (`POST /api/v1/penugasan/massal`) sebaliknya
**semua-atau-tidak**.

## Tes

```bash
TEST_DATABASE_URL="postgresql://...@ep-xxxx.<region>.aws.neon.tech/neondb?sslmode=require" go test ./...
```

Gunakan branch Neon khusus tes (jangan pakai database produksi) untuk `TEST_DATABASE_URL`.

Tanpa `TEST_DATABASE_URL` tes integrasi dilewati (unit test tetap jalan). Tes integrasi mencakup AC-1 s.d. AC-10,
termasuk 20 penugasan paralel untuk kuota terakhir (AC-5), serta tes yang memastikan setiap rute tercantum di
`openapi.yaml` (BASE-07). Ulangi tes konkurensi: `go test -count=20 -run TestAC5 ./internal/app/`
(`-race` butuh cgo; jalankan di Linux/CI).

### Catatan verifikasi AC-3 s.d. AC-7 (2026-12-08)

Dijalankan terhadap PostgreSQL 16 nyata (image `postgres:16-alpine`, Docker):

```bash
TEST_DATABASE_URL='postgres://...?...sslmode=disable' \
  go test -race -count=20 -run 'AC3|AC4|AC5|AC6|AC7|Pindah' ./internal/app/
```

Hasil: **20 ulangan berturut-turut hijau** (`ok`, 22,4 dtk), tanpa laporan data race; seluruh suite
(`go test -race -count=1 ./...`) juga hijau. AC-5 pada tiap ulangan
menghasilkan tepat **1×201** dan **19×409 `KUOTA_HABIS`**, dengan invarian `terpakai=1` dan status proyek `penuh`.
AC-6 memastikan pindah ke proyek penuh tetap 409 serta penugasan lama, `terpakai` kedua proyek, dan riwayat tidak
berubah; AC-7 memastikan pembatalan mengembalikan kuota (status kembali `terbit`) dan riwayat memuat alasannya.


## Deploy VPS (dapat diulang)

Target: `tim-3a@77.216.195.90`, app port `8105` (jangan ubah port). Rujukan: `BACA-SAYA.txt` dari dosen.

1. Siapkan `.env` tim (sumber rahasia, **jangan commit**). Wajib: `DATABASE_URL` (Neon `...neon.tech?...sslmode=require`), opsional `DATABASE_URL_UNPOOLED` (endpoint direct Neon untuk migrasi), `JWT_SECRET` (≥32 char), `CORS_ALLOWED_ORIGINS`, `APP_PORT=8105`, `SEED_DATA=false`, `PASSWORD_AWAL` (≥8), `KOORDINATOR_PASSWORD` (≥12). Contoh bentuk: `.env.example`.
2. Salin kode ke `~/app` dan salin `.env` ke `~/app/.env` (dan simpan salinan aman, mis. `~/capstone.env`).
3. Jalankan (hanya container `app` yang jalan dan hanya `APP_PORT=8105` yang dibuka — tidak ada container DB lokal):
   ```bash
   cd ~/app
   docker compose up -d --build --wait
   docker compose ps
   curl http://localhost:8105/healthz        # => {"status":"ok"}
   curl http://localhost:8105/openapi.yaml | head
   ```
4. Migrasi berjalan otomatis saat start (dicatat di `schema_migrations`). Cek dari Neon SQL Editor atau `psql "$DATABASE_URL" -c "SELECT versi FROM schema_migrations ORDER BY versi;"`.
5. Isi data client lewat impor CSV (`docs/bruno/contoh/` = `data-seed/` berkas bersama + modul-3; bukan `SEED_DATA`). Akun memakai `PASSWORD_AWAL`. Ambil token koordinator lalu impor berurutan:
   ```bash
   TOKEN=$(curl -s -X POST http://localhost:8105/api/v1/auth/login -H "Content-Type: application/json" \
     -d '{"username":"koordinator","password":"<KOORDINATOR_PASSWORD>"}' | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['token'])")
   for f in dosen mitra kelompok anggota proyek; do
     curl -s -X POST http://localhost:8105/api/v1/impor/$f -H "Authorization: Bearer $TOKEN" -F "berkas=@docs/bruno/contoh/$f.csv"
   done
   ```
6. Verifikasi dari luar VPS: `curl http://77.216.195.90:8105/healthz` dan `curl http://77.216.195.90:8105/openapi.yaml`.
7. Pastikan `.env`/`capstone.env` tidak masuk git (`git status`, `.gitignore` sudah mengabaikan `.env`).

## Dokumentasi API

- OpenAPI: `api/openapi.yaml` atau `GET /openapi.yaml` saat server jalan.
- Bruno: buka folder `docs/bruno` di Bruno, pilih environment **Lokal** / **Produksi** (`http://77.216.195.90:8105`), jalankan salah satu request di `01 Auth`
  (token tersimpan otomatis sebagai `token_<peran>`), lalu request lain.

## T4 Performa

```bash
DATABASE_URL=... go run ./cmd/seedgen -proyek 10000 -riwayat 60000   # data uji besar, dapat diulang
DATABASE_URL=... go run ./cmd/performa                                # EXPLAIN sebelum/sesudah + OFFSET vs keyset → docs/performa/
k6 run --vus 20 --duration 60s --summary-export loadtest/results/katalog.json loadtest/katalog.js
```

- Header `X-Query-Count` di setiap respons = jumlah query SQL (katalog selalu 2: total + data).
- Indeks katalog ada di `db/migrations/002_indeks_katalog.sql`; untuk pengukuran "sebelum", jalankan EXPLAIN
  (ANALYZE, BUFFERS) setelah `DROP INDEX` indeks tersebut, lalu bandingkan.
- Gunakan `127.0.0.1`, bukan `localhost`, saat mengukur di Windows (resolusi IPv6 menambah ±200 ms).
