# AI-LOG — Catatan Penggunaan AI

Setiap anggota yang memakai bantuan AI mencatat tanggal, nama anggota, ringkasan prompt, dan bagian yang dipakai.

| Tanggal | Anggota | Prompt ringkas | Bagian yang dipakai |
|---|---|---|---|
| 2026-12-08 | Ararya | Implementasi tugas T01–T05 (kuota proyek tetap 1, verifikasi alur revisi dan penutupan proyek, hapus ruang lingkup M3-12, sinkronisasi `openapi.yaml` & koleksi Bruno) serta runner benchmark T4 (`cmd/performa`). | `db/migrations/004_kuota_satu.sql`, `db/migrations/005_hapus_preferensi.sql`, `db/migrations/900_seed.sql`, `internal/modules/proyek/*`, `internal/app/app.go`, `internal/app/app_test.go`, `cmd/seedgen/main.go`, `cmd/performa/main.go`, `api/openapi.yaml`, `docs/bruno/*`, `README.md`. |
| 2026-12-13 | Ararya | T20/T21: ukur EXPLAIN sebelum/sesudah indeks, OFFSET vs keyset, dan k6 20 VU × 3 run pada branch tes Neon; temukan dan perbaiki pool koneksi (idle 2 → 20); tulis laporan T4. | `docs/performa/*`, `internal/database/database.go`. |
