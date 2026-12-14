-- Data seed client memakai kuota_kelompok 1–3; batas "tetap 1" dari 004 dilonggarkan.
ALTER TABLE proyek
  DROP CONSTRAINT proyek_kuota_kelompok_check,
  ADD CONSTRAINT proyek_kuota_kelompok_check CHECK (kuota_kelompok BETWEEN 1 AND 3);
