// Command seedgen mengisi data uji besar untuk tantangan T4 (Performa).
//
//	DATABASE_URL=... go run ./cmd/seedgen -proyek 10000 -riwayat 60000
//
// Benih acak tetap (setseed) sehingga hasilnya dapat diulang. Data uji lama (berawalan GEN-) dihapus lalu
// diisi ulang dalam SATU transaksi: gagal di tengah jalan tidak meninggalkan data setengah jadi.
package main

import (
	"flag"
	"log"
	"os"

	"github.com/Araryarch67/Kapro-backend/db"
	"github.com/Araryarch67/Kapro-backend/internal/database"
	"gorm.io/gorm"
)

func main() {
	nProyek := flag.Int("proyek", 10000, "jumlah proyek")
	nMitra := flag.Int("mitra", 300, "jumlah mitra")
	nRiwayat := flag.Int("riwayat", 60000, "jumlah baris riwayat penugasan (kelipatan 3)")
	nKelompok := flag.Int("kelompok", 2000, "jumlah kelompok (masing-masing 3 preferensi)")
	flag.Parse()

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL wajib diisi")
	}
	gdb, err := database.Open(url)
	if err != nil {
		log.Fatal(err)
	}
	if err := database.Migrate(gdb, db.Migrations); err != nil {
		log.Fatal(err)
	}
	nPenugasan := *nRiwayat / 3

	err = gdb.Transaction(func(tx *gorm.DB) error {
		steps := []struct {
			name string
			sql  string
			args []any
		}{
			{"hapus data uji lama", `
				-- trigger riwayat hanya-bertambah dimatikan sementara, HANYA di dalam transaksi ini dan hanya untuk baris GEN-
				ALTER TABLE riwayat_penugasan DISABLE TRIGGER trg_riwayat_hanya_tambah;
				DELETE FROM riwayat_penugasan WHERE penugasan_id IN (SELECT id FROM penugasan WHERE kode_kelompok LIKE 'GEN-%');
				ALTER TABLE riwayat_penugasan ENABLE TRIGGER trg_riwayat_hanya_tambah;
				DELETE FROM penugasan WHERE kode_kelompok LIKE 'GEN-%';
				DELETE FROM preferensi WHERE kode_kelompok LIKE 'GEN-%';
				DELETE FROM kelompok WHERE kode_kelompok LIKE 'GEN-%';
				DELETE FROM proyek WHERE kode_proyek LIKE 'GEN-%';
				DELETE FROM mitra WHERE kode_mitra LIKE 'GEN-%';
				SELECT setseed(0.42);`, nil},
			{"mitra", `INSERT INTO mitra (kode_mitra, nama, kontak_email)
				SELECT 'GEN-M' || lpad(i::text, 4, '0'), 'Mitra Uji ' || i, 'mitra' || i || '@contoh.example'
				FROM generate_series(1, ?) i`, []any{*nMitra}},
			{"proyek", `WITH kata AS (SELECT ARRAY['Sistem','Aplikasi','Portal','Dasbor','Platform','Layanan'] a,
					ARRAY['Antrean','Inventaris','Kasir','Reservasi','Monitoring','Analitik','Absensi','Pelaporan','Logistik','Rekomendasi'] b,
					ARRAY['Puskesmas','UMKM','Kelurahan','Sekolah','Gudang','Kampus','Koperasi','Rumah Sakit'] c,
					ARRAY['go','react','vue','flutter','python','laravel','postgresql','mysql','docker','kotlin','nodejs','svelte'] t)
				INSERT INTO proyek (kode_proyek, kode_mitra, judul, deskripsi, teknologi, kuota_kelompok, status, diterbitkan_pada, dibuat_pada)
				SELECT 'GEN-P' || lpad(i::text, 6, '0'),
					'GEN-M' || lpad((1 + (i % ?))::text, 4, '0'),
					a[1 + floor(random()*6)::int] || ' ' || b[1 + floor(random()*10)::int] || ' ' || c[1 + floor(random()*8)::int] || ' ' || i,
					'Proyek uji nomor ' || i || ' untuk mengukur performa katalog dengan data besar dan pencarian kata kunci.',
					ARRAY(SELECT DISTINCT t[1 + floor(random()*12)::int] FROM generate_series(1, 1 + (i % 3))),
					1 + (i % 3),
					CASE WHEN i % 10 < 8 THEN 'terbit' WHEN i % 10 = 8 THEN 'draf' ELSE 'diajukan' END,
					CASE WHEN i % 10 < 8 THEN now() - random() * interval '365 days' END,
					now() - interval '400 days'
				FROM generate_series(1, ?) i, kata`, []any{*nMitra, *nProyek}},
			{"kelompok", `INSERT INTO kelompok (kode_kelompok, nama, pembimbing)
				SELECT 'GEN-K' || lpad(i::text, 5, '0'), 'Kelompok Uji ' || i, 'DSN-001' FROM generate_series(1, ?) i`, []any{*nKelompok}},
			{"penugasan (dibatalkan, tidak memakai kuota)", `INSERT INTO penugasan (kode_kelompok, kode_proyek, status, ditetapkan_oleh, waktu, alasan)
				SELECT 'GEN-K' || lpad((1 + i % ?)::text, 5, '0'), 'GEN-P' || lpad((1 + i % ?)::text, 6, '0'), 'dibatalkan',
					(SELECT id FROM pengguna WHERE peran = 'koordinator' ORDER BY id LIMIT 1), now() - random() * interval '365 days', 'data uji'
				FROM generate_series(1, ?) i`, []any{*nKelompok, *nProyek, nPenugasan}},
			{"riwayat (tugaskan, pindah, batal per penugasan)", `INSERT INTO riwayat_penugasan (penugasan_id, aksi, dari_proyek, ke_proyek, oleh, waktu, alasan)
				SELECT p.id, x.aksi, CASE WHEN x.aksi <> 'tugaskan' THEN p.kode_proyek END, CASE WHEN x.aksi <> 'batal' THEN p.kode_proyek END,
					p.ditetapkan_oleh, p.waktu + x.n * interval '1 hour', 'data uji'
				FROM penugasan p CROSS JOIN (VALUES (0, 'tugaskan'), (1, 'pindah'), (2, 'batal')) AS x(n, aksi)
				WHERE p.kode_kelompok LIKE 'GEN-%'`, nil},
			{"preferensi (3 per kelompok)", `INSERT INTO preferensi (kode_kelompok, kode_proyek, peringkat)
				SELECT 'GEN-K' || lpad(k::text, 5, '0'), 'GEN-P' || lpad((1 + (k * 7 + r * 1000) % ?)::text, 6, '0'), r
				FROM generate_series(1, ?) k, generate_series(1, 3) r`, []any{*nProyek, *nKelompok}},
			{"statistik planner", `ANALYZE proyek; ANALYZE riwayat_penugasan; ANALYZE penugasan; ANALYZE preferensi`, nil},
		}
		for _, s := range steps {
			if err := tx.Exec(s.sql, s.args...).Error; err != nil {
				return err
			}
			log.Println("selesai:", s.name)
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	var counts struct{ Proyek, Riwayat, Preferensi int64 }
	gdb.Raw(`SELECT (SELECT count(*) FROM proyek) AS proyek, (SELECT count(*) FROM riwayat_penugasan) AS riwayat,
		(SELECT count(*) FROM preferensi) AS preferensi`).Scan(&counts)
	log.Printf("jumlah baris: proyek=%d riwayat_penugasan=%d preferensi=%d", counts.Proyek, counts.Riwayat, counts.Preferensi)
}
