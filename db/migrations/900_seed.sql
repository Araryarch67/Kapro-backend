-- 900_seed.sql: data seed FIKTIF untuk demo dan pengembangan. Semua akun berkata sandi: rahasia123
-- (ganti kata sandi koordinator di server publik). Data besar T4: go run ./cmd/seedgen.

INSERT INTO pengguna (username, password_hash, peran, nama) VALUES
  ('koordinator', '$2a$12$2uzoXtuVl78PXY8jrLaDt.dVdHtb8mRODCHMmQTr1bX1bErvnw8SK', 'koordinator', 'Koordinator Capstone'),
  ('MTR-001',     '$2a$12$2uzoXtuVl78PXY8jrLaDt.dVdHtb8mRODCHMmQTr1bX1bErvnw8SK', 'mitra', 'PT Nusantara Digital'),
  ('MTR-002',     '$2a$12$2uzoXtuVl78PXY8jrLaDt.dVdHtb8mRODCHMmQTr1bX1bErvnw8SK', 'mitra', 'CV Arunika Teknologi'),
  ('MTR-003',     '$2a$12$2uzoXtuVl78PXY8jrLaDt.dVdHtb8mRODCHMmQTr1bX1bErvnw8SK', 'mitra', 'PT Samudra Data'),
  ('DSN-001',     '$2a$12$2uzoXtuVl78PXY8jrLaDt.dVdHtb8mRODCHMmQTr1bX1bErvnw8SK', 'dosen', 'Dosen Pembimbing Satu'),
  ('DSN-002',     '$2a$12$2uzoXtuVl78PXY8jrLaDt.dVdHtb8mRODCHMmQTr1bX1bErvnw8SK', 'dosen', 'Dosen Pembimbing Dua'),
  ('5099000001',  '$2a$12$2uzoXtuVl78PXY8jrLaDt.dVdHtb8mRODCHMmQTr1bX1bErvnw8SK', 'mahasiswa', 'Andi Pratama'),
  ('5099000002',  '$2a$12$2uzoXtuVl78PXY8jrLaDt.dVdHtb8mRODCHMmQTr1bX1bErvnw8SK', 'mahasiswa', 'Bunga Lestari'),
  ('5099000003',  '$2a$12$2uzoXtuVl78PXY8jrLaDt.dVdHtb8mRODCHMmQTr1bX1bErvnw8SK', 'mahasiswa', 'Citra Wulandari'),
  ('5099000004',  '$2a$12$2uzoXtuVl78PXY8jrLaDt.dVdHtb8mRODCHMmQTr1bX1bErvnw8SK', 'mahasiswa', 'Dimas Saputra'),
  ('5099000005',  '$2a$12$2uzoXtuVl78PXY8jrLaDt.dVdHtb8mRODCHMmQTr1bX1bErvnw8SK', 'mahasiswa', 'Eka Ramadhan'),
  ('5099000006',  '$2a$12$2uzoXtuVl78PXY8jrLaDt.dVdHtb8mRODCHMmQTr1bX1bErvnw8SK', 'mahasiswa', 'Fajar Nugroho'),
  ('5099000007',  '$2a$12$2uzoXtuVl78PXY8jrLaDt.dVdHtb8mRODCHMmQTr1bX1bErvnw8SK', 'mahasiswa', 'Gita Permata'),
  ('5099000008',  '$2a$12$2uzoXtuVl78PXY8jrLaDt.dVdHtb8mRODCHMmQTr1bX1bErvnw8SK', 'mahasiswa', 'Hana Safitri');

INSERT INTO mitra (kode_mitra, nama, kontak_email, deskripsi) VALUES
  ('MTR-001', 'PT Nusantara Digital', 'kontak@nusantara-digital.example', 'Perusahaan perangkat lunak layanan publik'),
  ('MTR-002', 'CV Arunika Teknologi', 'halo@arunika.example', 'Studio pengembangan aplikasi seluler'),
  ('MTR-003', 'PT Samudra Data', 'info@samudradata.example', 'Konsultan analitik data');

INSERT INTO kelompok (kode_kelompok, nama, pembimbing) VALUES
  ('KLP-01', 'Kelompok Elang', 'DSN-001'),
  ('KLP-02', 'Kelompok Rajawali', 'DSN-001'),
  ('KLP-03', 'Kelompok Merpati', 'DSN-002'),
  ('KLP-04', 'Kelompok Cendrawasih', 'DSN-002');

INSERT INTO anggota_kelompok (kode_kelompok, nrp, nama, angkatan) VALUES
  ('KLP-01', '5099000001', 'Andi Pratama', 2023), ('KLP-01', '5099000002', 'Bunga Lestari', 2023),
  ('KLP-02', '5099000003', 'Citra Wulandari', 2023), ('KLP-02', '5099000004', 'Dimas Saputra', 2023),
  ('KLP-03', '5099000005', 'Eka Ramadhan', 2023), ('KLP-03', '5099000006', 'Fajar Nugroho', 2022),
  ('KLP-04', '5099000007', 'Gita Permata', 2023), ('KLP-04', '5099000008', 'Hana Safitri', 2023);

INSERT INTO proyek (kode_mitra, judul, deskripsi, teknologi, kuota_kelompok, status, diterbitkan_pada) VALUES
  ('MTR-001', 'Sistem Antrean Puskesmas', 'Aplikasi antrean daring untuk puskesmas dengan notifikasi giliran.', '{go,react,postgresql}', 2, 'terbit', now() - interval '3 day'),
  ('MTR-001', 'Portal Layanan Kelurahan', 'Portal pengajuan surat keterangan warga secara daring.', '{laravel,mysql}', 1, 'terbit', now() - interval '2 day'),
  ('MTR-002', 'Aplikasi Kasir UMKM', 'Aplikasi kasir seluler sederhana untuk usaha mikro dengan laporan harian.', '{flutter,firebase}', 3, 'terbit', now() - interval '1 day'),
  ('MTR-003', 'Dasbor Analitik Penjualan', 'Dasbor interaktif untuk memantau tren penjualan per wilayah.', '{python,react,postgresql}', 1, 'terbit', now()),
  ('MTR-003', 'Prediksi Permintaan Stok', 'Model prediksi permintaan stok gudang berbasis data historis.', '{python}', 1, 'diajukan', NULL),
  ('MTR-002', 'Aplikasi Reservasi Lapangan', 'Reservasi lapangan olahraga dengan pembayaran di tempat.', '{go,vue}', 2, 'draf', NULL);
