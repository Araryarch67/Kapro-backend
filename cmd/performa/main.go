package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/Araryarch67/Kapro-backend/db"
	"github.com/Araryarch67/Kapro-backend/internal/database"
	"gorm.io/gorm"
)

type variant struct {
	name string
	sql  string
}

var katalogVariants = []variant{
	{
		name: "Varian 1: Tanpa filter (urut terbaru, limit 20)",
		sql: `SELECT p.*, m.nama AS nama_mitra, p.kuota_kelompok - p.terpakai AS sisa_kuota
FROM proyek p JOIN mitra m ON m.kode_mitra = p.kode_mitra
WHERE p.status = 'terbit'
ORDER BY p.diterbitkan_pada DESC, p.kode_proyek DESC
LIMIT 21`,
	},
	{
		name: "Varian 2: Filter teknologi (go, react)",
		sql: `SELECT p.*, m.nama AS nama_mitra, p.kuota_kelompok - p.terpakai AS sisa_kuota
FROM proyek p JOIN mitra m ON m.kode_mitra = p.kode_mitra
WHERE p.status = 'terbit' AND p.teknologi && ARRAY['go','react']::text[]
ORDER BY p.diterbitkan_pada DESC, p.kode_proyek DESC
LIMIT 21`,
	},
	{
		name: "Varian 3: Kata kunci (q=antrean)",
		sql: `SELECT p.*, m.nama AS nama_mitra, p.kuota_kelompok - p.terpakai AS sisa_kuota
FROM proyek p JOIN mitra m ON m.kode_mitra = p.kode_mitra
WHERE p.status = 'terbit' AND (p.judul || ' ' || p.deskripsi) ILIKE '%antrean%'
ORDER BY p.diterbitkan_pada DESC, p.kode_proyek DESC
LIMIT 21`,
	},
	{
		name: "Varian 4: Gabungan (teknologi=flutter + q=kasir + urut=judul)",
		sql: `SELECT p.*, m.nama AS nama_mitra, p.kuota_kelompok - p.terpakai AS sisa_kuota
FROM proyek p JOIN mitra m ON m.kode_mitra = p.kode_mitra
WHERE p.status = 'terbit' AND p.teknologi && ARRAY['flutter']::text[] AND (p.judul || ' ' || p.deskripsi) ILIKE '%kasir%'
ORDER BY p.judul ASC, p.kode_proyek ASC
LIMIT 21`,
	},
}

func explain(gdb *gorm.DB, query string) (string, error) {
	var lines []string
	if err := gdb.Raw("EXPLAIN (ANALYZE, BUFFERS) " + query).Scan(&lines).Error; err != nil {
		return "", err
	}
	return strings.Join(lines, "\n"), nil
}

func runVariants(gdb *gorm.DB, header string) (string, error) {
	var b strings.Builder
	b.WriteString(header + "\n\n")
	for _, v := range katalogVariants {
		plan, err := explain(gdb, v.sql)
		if err != nil {
			return "", fmt.Errorf("%s: %w", v.name, err)
		}
		b.WriteString("=== " + v.name + " ===\n")
		b.WriteString(plan + "\n\n")
	}
	return b.String(), nil
}

func medianMs(durs []time.Duration) float64 {
	sort.Slice(durs, func(i, j int) bool { return durs[i] < durs[j] })
	n := len(durs)
	if n == 0 {
		return 0
	}
	if n%2 == 1 {
		return float64(durs[n/2].Microseconds()) / 1000.0
	}
	return float64((durs[n/2-1]+durs[n/2]).Microseconds()) / 2000.0
}

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL wajib diisi (jalankan seedgen terlebih dahulu)")
	}
	gdb, err := database.Open(url)
	if err != nil {
		log.Fatal(err)
	}
	if err := database.Migrate(gdb, db.Migrations, os.Getenv("SEED_DATA") == "true"); err != nil {
		log.Fatal(err)
	}

	var pgVersion string
	gdb.Raw("SELECT version()").Scan(&pgVersion)

	tables := []string{"mitra", "proyek", "kelompok", "penugasan", "riwayat_penugasan", "pengguna"}
	var countLines []string
	for _, tbl := range tables {
		var n int64
		gdb.Raw("SELECT count(*) FROM " + tbl).Scan(&n)
		countLines = append(countLines, fmt.Sprintf("  %-20s : %d", tbl, n))
	}

	spec := fmt.Sprintf("Waktu ukur : %s\nMesin      : %s/%s (%d CPU)\nPostgreSQL : %s\nJumlah baris:\n%s",
		time.Now().Format(time.RFC3339), runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), pgVersion, strings.Join(countLines, "\n"))

	outDir := filepath.Join("docs", "performa")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	// 1. Sebelum indeks (drop 002_indeks_katalog.sql, VACUUM ANALYZE, EXPLAIN)
	log.Println("Menghapus indeks 002 untuk pengukuran SEBELUM...")
	dropSQL := `DROP INDEX IF EXISTS ix_proyek_terbit_baru, ix_proyek_terbit_judul, ix_proyek_teknologi, ix_proyek_teks_trgm;`
	if err := gdb.Exec(dropSQL).Error; err != nil {
		log.Fatal(err)
	}
	if err := gdb.Exec("VACUUM ANALYZE proyek").Error; err != nil {
		log.Fatal(err)
	}
	sebelum, err := runVariants(gdb, "=== EXPLAIN (ANALYZE, BUFFERS) SEBELUM INDEKS 002 ===\n"+spec)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "explain-sebelum.txt"), []byte(sebelum), 0o644); err != nil {
		log.Fatal(err)
	}
	log.Println("Tersimpan: docs/performa/explain-sebelum.txt")

	// 2. Sesudah indeks (pasang kembali 002_indeks_katalog.sql, VACUUM ANALYZE, EXPLAIN)
	log.Println("Memasang kembali indeks 002 untuk pengukuran SESUDAH...")
	idxSQL, err := db.Migrations.ReadFile("migrations/002_indeks_katalog.sql")
	if err != nil {
		log.Fatal(err)
	}
	if err := gdb.Exec(string(idxSQL)).Error; err != nil {
		log.Fatal(err)
	}
	if err := gdb.Exec("VACUUM ANALYZE proyek").Error; err != nil {
		log.Fatal(err)
	}
	sesudah, err := runVariants(gdb, "=== EXPLAIN (ANALYZE, BUFFERS) SESUDAH INDEKS 002 ===\n"+spec)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "explain-sesudah.txt"), []byte(sesudah), 0o644); err != nil {
		log.Fatal(err)
	}
	log.Println("Tersimpan: docs/performa/explain-sesudah.txt")

	// 3. Perbandingan OFFSET vs Keyset pada halaman 1, 100, 400 (limit 25, 30 kali tiap titik)
	log.Println("Mengukur OFFSET vs Keyset pada halaman 1, 100, 400 (limit 25, 30 iterasi)...")
	pages := []int{1, 100, 400}
	const limit = 25
	const iters = 30
	var cmp strings.Builder
	cmp.WriteString("=== OFFSET vs KEYSET (limit=25, 30 iterasi, median ms) ===\n" + spec + "\n\n")
	cmp.WriteString(fmt.Sprintf("%-10s | %-15s | %-15s\n", "Halaman", "OFFSET (ms)", "Keyset (ms)"))
	cmp.WriteString(strings.Repeat("-", 46) + "\n")

	type cursorRow struct {
		DiterbitkanPada time.Time
		KodeProyek      string
	}
	for _, pg := range pages {
		offset := (pg - 1) * limit
		var offDurs, keyDurs []time.Duration

		// Ambil cursor tepat sebelum halaman pg (baris ke-offset)
		var cur cursorRow
		if offset > 0 {
			gdb.Raw(`SELECT diterbitkan_pada, kode_proyek FROM proyek WHERE status = 'terbit'
				ORDER BY diterbitkan_pada DESC, kode_proyek DESC OFFSET ? LIMIT 1`, offset-1).Scan(&cur)
		}

		for i := 0; i < iters; i++ {
			t0 := time.Now()
			var rows []map[string]any
			gdb.Raw(`SELECT p.kode_proyek, p.judul, m.nama AS nama_mitra FROM proyek p
				JOIN mitra m ON m.kode_mitra = p.kode_mitra
				WHERE p.status = 'terbit'
				ORDER BY p.diterbitkan_pada DESC, p.kode_proyek DESC
				LIMIT ? OFFSET ?`, limit, offset).Scan(&rows)
			offDurs = append(offDurs, time.Since(t0))

			t1 := time.Now()
			var krows []map[string]any
			if offset == 0 {
				gdb.Raw(`SELECT p.kode_proyek, p.judul, m.nama AS nama_mitra FROM proyek p
					JOIN mitra m ON m.kode_mitra = p.kode_mitra
					WHERE p.status = 'terbit'
					ORDER BY p.diterbitkan_pada DESC, p.kode_proyek DESC
					LIMIT ?`, limit).Scan(&krows)
			} else {
				gdb.Raw(`SELECT p.kode_proyek, p.judul, m.nama AS nama_mitra FROM proyek p
					JOIN mitra m ON m.kode_mitra = p.kode_mitra
					WHERE p.status = 'terbit' AND (p.diterbitkan_pada, p.kode_proyek) < (?, ?)
					ORDER BY p.diterbitkan_pada DESC, p.kode_proyek DESC
					LIMIT ?`, cur.DiterbitkanPada, cur.KodeProyek, limit).Scan(&krows)
			}
			keyDurs = append(keyDurs, time.Since(t1))
		}
		cmp.WriteString(fmt.Sprintf("%-10d | %-15.3f | %-15.3f\n", pg, medianMs(offDurs), medianMs(keyDurs)))
	}
	if err := os.WriteFile(filepath.Join(outDir, "offset-vs-keyset.txt"), []byte(cmp.String()), 0o644); err != nil {
		log.Fatal(err)
	}
	log.Println("Tersimpan: docs/performa/offset-vs-keyset.txt")
}
