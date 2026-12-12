# Laporan T4 Performa — Katalog Proyek

Diukur pada 13 Des 2026 oleh Ararya. Semua angka adalah hasil ukur tim sendiri; berkas mentah ada di folder ini.

## Lingkungan

| | |
|---|---|
| Database | Neon, project `kapro-database`, branch tes `perf-t4` (salinan produksi + data uji), PostgreSQL 18.7 aarch64, region aws-ap-southeast-1 |
| Data | proyek 10.003, riwayat_penugasan 60.006, penugasan 20.003, kelompok 2.060, mitra 301 (`go run ./cmd/seedgen -proyek 10000 -riwayat 60000`, benih tetap `setseed(0.42)`) |
| API | `cmd/server` di laptop (Windows, 24 CPU), terhubung ke branch tes lewat internet (RTT ±30 ms per query) |
| Beban | k6 (`grafana/k6` di Docker), `loadtest/katalog.js`, 20 VU × 60 detik, 3 run |

Database produksi tidak disentuh: `cmd/performa` menghapus lalu memasang ulang indeks, sehingga hanya boleh dijalankan pada branch tes.

## 1. EXPLAIN sebelum vs sesudah indeks 002

`go run ./cmd/performa` (VACUUM ANALYZE sebelum tiap pengukuran). Detail: `explain-sebelum.txt`, `explain-sesudah.txt`.

| Varian | Sebelum | Sesudah |
|---|---|---|
| 1. Tanpa filter, urut terbaru | 5,48 ms, Seq Scan + Sort | 0,16 ms, Index Scan `ix_proyek_terbit_baru` |
| 2. Filter teknologi (go, react) | 3,72 ms, Seq Scan + Sort | 0,27 ms, Index Scan `ix_proyek_terbit_baru` |
| 3. Kata kunci `antrean` | 8,19 ms, Seq Scan + Sort | 0,37 ms, Index Scan `ix_proyek_terbit_baru` |
| 4. Gabungan (flutter + `kasir`, urut judul) | 3,17 ms, Seq Scan + Sort | 1,70 ms, Index Scan `ix_proyek_terbit_judul` |

Tidak ada Seq Scan pada `proyek` sesudah indeks; keempat varian turun.

Alasan tiap indeks:
- `ix_proyek_terbit_baru (diterbitkan_pada DESC, kode_proyek DESC) WHERE status='terbit'`: urutan bawaan katalog dan kunci keyset; planner membaca 21 baris pertama langsung dari indeks tanpa sort. Parsial karena katalog hanya menampilkan proyek terbit.
- `ix_proyek_terbit_judul (judul, kode_proyek) WHERE status='terbit'`: sama untuk `urut=judul`.
- `ix_proyek_teknologi` (GIN) dan `ix_proyek_teks_trgm` (GIN trigram): untuk filter teknologi/kata kunci yang sangat selektif. Pada data uji ini filternya cukup longgar sehingga planner memilih membaca indeks urutan dan menyaring sambil jalan (berhenti setelah 21 baris), yang lebih murah.

## 2. OFFSET vs keyset (limit 25, 30 kali, median)

Detail: `offset-vs-keyset.txt`.

| Halaman | OFFSET | Keyset |
|---|---|---|
| 1 | 34,38 ms | 34,53 ms |
| 100 | 36,28 ms | 34,00 ms |
| 400 | 37,04 ms | 32,96 ms |

Keyset halaman 400 = 0,95× halaman 1 (target ≤ 1,5×). Angka didominasi RTT laptop–Neon (±30 ms); selisih murni di database terlihat pada uji Postgres lokal yang sama: OFFSET 0,52 → 3,81 ms (halaman 1 → 400), keyset tetap ±0,5 ms.

## 3. Uji beban k6 (20 VU × 60 detik)

Ringkasan JSON: `k6-run1.json` … `k6-run3.json` (sesudah perbaikan), `k6-sebelum-pool/` (sebelum).

| Run | Sebelum perbaikan pool: p95 | Sesudah: p95 | Sesudah: median | Galat | Permintaan |
|---|---|---|---|---|---|
| 1 | 521 ms ✗ | 115 ms ✓ | 75,6 ms | 0% | 14.480 |
| 2 | 485 ms ✗ | 118 ms ✓ | 75,5 ms | 0% | 14.625 |
| 3 | 479 ms ✗ | 99 ms ✓ | 73,3 ms | 0% | 15.655 |

Masalah yang ditemukan: `SetMaxIdleConns(2)` dengan `SetMaxOpenConns(20)`. Pada 20 permintaan bersamaan, 18 koneksi ditutup setiap kali selesai lalu dibuka lagi, dan tiap koneksi baru ke Neon butuh handshake TLS ±300 ms. Perbaikan: `SetMaxIdleConns(20)` di `internal/database/database.go`. Sesudahnya p95 < 200 ms dan galat 0% pada ketiga run.

Catatan: uji ini dijalankan dari laptop, bukan dari VPS. Di VPS, RTT ke Neon bergantung pada lokasi VPS; ulangi dengan `BASE_URL=http://77.216.195.90:8105` dan akun yang ada di produksi bila perlu angka VPS.

## 4. Jumlah query per permintaan

`TestT4JumlahQueryKatalog` memanggil katalog dengan limit 10 dan 100 dan memeriksa header `X-Query-Count` ≤ 2: lulus. Check k6 `maks. 2 query` juga 100% pada semua run (data + total, tidak bergantung pada limit).

## Cara mengulang

```bash
# DATABASE_URL = branch tes Neon, BUKAN produksi
go run ./cmd/seedgen -proyek 10000 -riwayat 60000
go run ./cmd/performa
docker run --rm -v "$PWD:/w" -w /w grafana/k6 run --vus 20 --duration 60s \
  -e BASE_URL=http://host.docker.internal:8105 -e USERNAME=<akun> -e PASSWORD=<sandi> \
  --summary-export docs/performa/k6-run1.json loadtest/katalog.js
```
