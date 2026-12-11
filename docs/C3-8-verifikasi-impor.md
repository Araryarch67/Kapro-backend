# C3 No. 8 — Verifikasi Impor Idempoten (Upsert)

Tanggal verifikasi: 2026-12-11 (berdasarkan kode & tes di workspace)

## Hasil per butir

1. **Impor ulang CSV dengan nama berubah → data lama diperbarui.**  
   Lolos. `POST /api/v1/impor/mitra` dua kali dengan `kode_mitra` sama dan nama berbeda menghasilkan nama baru tersimpan (`PT Baru Sekali`), tanpa duplikat. (`internal/modules/impor/service.go` upsert `ON CONFLICT ... DO UPDATE`; tes: `TestImporIdempoten`).

2. **NRP berpindah kelompok → `kode_kelompok` diperbarui, tidak ada baris ganda.**  
   Lolos. Impor anggota dengan NRP yang sudah ada pada kelompok lain memindahkan `kode_kelompok` ke nilai baru; `COUNT(nrp)=1` tetap. Impor ulang berkas anggota yang sama tidak menambah baris. (upsert `anggota_kelompok` ON CONFLICT (nrp); tes: `TestImporIdempoten`).

3. **Username yang dipakai peran lain ditolak (pesan "sudah dipakai peran lain").**  
   Lolos. Username yang sudah terikat peran berbeda ditolak per baris dengan alasan `username <x> sudah dipakai peran lain` (bukan crash). Diverifikasi dua arah: NRP mahasiswa dicoba sebagai pembimbing (dosen), dan kode mitra dicoba sebagai NRP mahasiswa. (`upsertUser` menolak konflik peran; tes: `TestImporIdempoten`).

4. **Catat perilaku baris salah sesuai Kamus (laporan per baris).**  
   Lolos. Baris salah masuk ke `data.gagal[]` dengan `line` dan `reason`; baris valid tetap diproses (`diproses/berhasil/gagal` dilaporkan). Contoh: email tidak valid → baris gagal, baris lain berhasil. (tes: `TestImporIdempoten`).

5. **Setiap butir punya tes.**  
   Lolos. Cakupan otomatis: `internal/modules/impor/impor_test.go` (`TestAngkatanFromNRP`) dan `internal/app/app_test.go` (`TestImporIdempoten`, integrasi DB nyata) yang mencakup butir 1-4 + kasus impor-ulang-sama (jumlah tetap) untuk mitra dan anggota.

## Acceptance criteria

- Impor dua kali dengan berkas sama: jumlah baris tetap. ✅ (mitra & anggota)
- Impor dengan nama diubah: nama baru tersimpan. ✅
- Pindah kelompok berdasarkan NRP bekerja. ✅ (tanpa baris ganda)
- Konflik peran → baris dilaporkan, bukan crash. ✅ (pesan mengandung "sudah dipakai peran lain")
- Setiap butir punya tes. ✅

## Bukti eksekusi tes

- `go test ./internal/modules/impor/ -count=1` → ok
- `go test ./... -count=1` → ok (semua paket)
- `go test -run TestImporIdempoten ./internal/app/ -count=1` → ok

Catatan: `TestImporIdempoten` adalah tes integrasi (butuh `TEST_DATABASE_URL`); pada run ini DB tes tersedia sehingga tes berjalan (tidak di-skip).
