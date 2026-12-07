DO $$
DECLARE
  c RECORD;
BEGIN
  WITH ranked AS (
    SELECT id, kode_proyek,
           ROW_NUMBER() OVER (PARTITION BY kode_proyek ORDER BY waktu ASC, id ASC) AS rn
    FROM penugasan
    WHERE status IN ('draf', 'diumumkan')
      AND kode_proyek IN (SELECT kode_proyek FROM proyek WHERE terpakai > 1)
  )
  UPDATE penugasan
  SET status = 'dibatalkan',
      alasan = COALESCE(alasan, 'migrasi kuota proyek tetap 1')
  WHERE id IN (SELECT id FROM ranked WHERE rn > 1);

  UPDATE proyek
  SET terpakai = 1,
      status = CASE WHEN status = 'terbit' THEN 'penuh' ELSE status END
  WHERE terpakai > 1;

  UPDATE proyek
  SET kuota_kelompok = 1,
      status = CASE WHEN status = 'terbit' AND terpakai = 1 THEN 'penuh' ELSE status END
  WHERE kuota_kelompok <> 1;

  FOR c IN
    SELECT conname
    FROM pg_constraint
    WHERE conrelid = 'proyek'::regclass
      AND contype = 'c'
      AND pg_get_constraintdef(oid) LIKE '%kuota_kelompok%'
      AND pg_get_constraintdef(oid) NOT LIKE '%terpakai%'
  LOOP
    EXECUTE format('ALTER TABLE proyek DROP CONSTRAINT %I', c.conname);
  END LOOP;
END $$;

ALTER TABLE proyek
  ALTER COLUMN kuota_kelompok SET DEFAULT 1,
  ADD CONSTRAINT proyek_kuota_kelompok_check CHECK (kuota_kelompok = 1);
