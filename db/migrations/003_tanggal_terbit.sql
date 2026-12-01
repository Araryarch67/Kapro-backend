ALTER TABLE proyek ADD CONSTRAINT proyek_terbit_punya_tanggal
  CHECK (status NOT IN ('terbit', 'penuh') OR diterbitkan_pada IS NOT NULL);
