-- 002_indeks_katalog.sql: indeks katalog T4. Untuk pengukuran "sebelum", jalankan query katalog
-- tanpa berkas ini (DROP INDEX ...), lalu bandingkan EXPLAIN (ANALYZE, BUFFERS) sesudahnya.

-- urut=terbaru (bawaan) + keyset (diterbitkan_pada, kode_proyek)
CREATE INDEX ix_proyek_terbit_baru ON proyek (diterbitkan_pada DESC, kode_proyek DESC)
  WHERE status = 'terbit';
-- urut=judul + keyset (judul, kode_proyek)
CREATE INDEX ix_proyek_terbit_judul ON proyek (judul, kode_proyek) WHERE status = 'terbit';
-- filter teknologi: teknologi && $1 (salah satu)
CREATE INDEX ix_proyek_teknologi ON proyek USING GIN (teknologi);
-- kata kunci: (judul || ' ' || deskripsi) ILIKE $1
CREATE INDEX ix_proyek_teks_trgm ON proyek USING GIN ((judul || ' ' || deskripsi) gin_trgm_ops);
