CREATE INDEX ix_proyek_terbit_baru ON proyek (diterbitkan_pada DESC, kode_proyek DESC)
  WHERE status = 'terbit';
CREATE INDEX ix_proyek_terbit_judul ON proyek (judul, kode_proyek) WHERE status = 'terbit';
CREATE INDEX ix_proyek_teknologi ON proyek USING GIN (teknologi);
CREATE INDEX ix_proyek_teks_trgm ON proyek USING GIN ((judul || ' ' || deskripsi) gin_trgm_ops);
