-- 001_skema.sql: tabel, constraint, dan indeks dasar KaPro (Modul 3-A).
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE pengguna (
  id            BIGSERIAL PRIMARY KEY,
  username      TEXT NOT NULL UNIQUE,  -- nrp / kode_dosen / kode_mitra / akun koordinator
  password_hash TEXT NOT NULL,
  peran         TEXT NOT NULL CHECK (peran IN ('mahasiswa','dosen','mitra','koordinator')),
  nama          TEXT NOT NULL
);

CREATE TABLE mitra (
  kode_mitra   TEXT PRIMARY KEY,
  nama         TEXT NOT NULL,
  kontak_email TEXT NOT NULL,
  deskripsi    TEXT,
  status       TEXT NOT NULL DEFAULT 'aktif' CHECK (status IN ('aktif','nonaktif'))
);

CREATE SEQUENCE proyek_seq;

CREATE TABLE proyek (
  kode_proyek      TEXT PRIMARY KEY DEFAULT 'PRJ-' || lpad(nextval('proyek_seq')::text, 6, '0'),
  kode_mitra       TEXT NOT NULL REFERENCES mitra(kode_mitra),
  judul            TEXT NOT NULL CHECK (char_length(judul) BETWEEN 5 AND 200),
  deskripsi        TEXT NOT NULL CHECK (char_length(deskripsi) BETWEEN 20 AND 5000),
  teknologi        TEXT[] NOT NULL DEFAULT '{}',
  kuota_kelompok   SMALLINT NOT NULL CHECK (kuota_kelompok BETWEEN 1 AND 3),
  terpakai         SMALLINT NOT NULL DEFAULT 0,
  status           TEXT NOT NULL DEFAULT 'draf'
                   CHECK (status IN ('draf','diajukan','terbit','ditolak','penuh','ditutup')),
  alasan_penolakan TEXT,
  dibuat_pada      TIMESTAMPTZ NOT NULL DEFAULT now(),
  diterbitkan_pada TIMESTAMPTZ,
  CHECK (terpakai BETWEEN 0 AND kuota_kelompok),
  CHECK (status <> 'ditolak' OR alasan_penolakan IS NOT NULL)
);
CREATE INDEX ix_proyek_mitra ON proyek (kode_mitra);

CREATE TABLE kelompok (
  kode_kelompok TEXT PRIMARY KEY,
  nama          TEXT NOT NULL,
  pembimbing    TEXT NOT NULL            -- kode_dosen
);
CREATE INDEX ix_kelompok_pembimbing ON kelompok (pembimbing);

CREATE TABLE anggota_kelompok (
  kode_kelompok TEXT NOT NULL REFERENCES kelompok(kode_kelompok),
  nrp           TEXT NOT NULL UNIQUE,    -- satu mahasiswa satu kelompok
  nama          TEXT NOT NULL,
  angkatan      SMALLINT,
  PRIMARY KEY (kode_kelompok, nrp)
);

CREATE TABLE penugasan (
  id              BIGSERIAL PRIMARY KEY,
  kode_kelompok   TEXT NOT NULL REFERENCES kelompok(kode_kelompok),
  kode_proyek     TEXT NOT NULL REFERENCES proyek(kode_proyek),
  status          TEXT NOT NULL DEFAULT 'draf'
                  CHECK (status IN ('draf','diumumkan','dibatalkan')),
  ditetapkan_oleh BIGINT NOT NULL REFERENCES pengguna(id),
  waktu           TIMESTAMPTZ NOT NULL DEFAULT now(),
  alasan          TEXT
);
-- aturan 2: satu kelompok paling banyak satu penugasan aktif
CREATE UNIQUE INDEX uq_penugasan_aktif ON penugasan (kode_kelompok)
  WHERE status IN ('draf','diumumkan');
CREATE INDEX ix_penugasan_proyek ON penugasan (kode_proyek) WHERE status <> 'dibatalkan';

CREATE TABLE riwayat_penugasan (
  id           BIGSERIAL PRIMARY KEY,
  penugasan_id BIGINT NOT NULL REFERENCES penugasan(id),
  aksi         TEXT NOT NULL CHECK (aksi IN ('tugaskan','pindah','batal','umumkan')),
  dari_proyek  TEXT REFERENCES proyek(kode_proyek),
  ke_proyek    TEXT REFERENCES proyek(kode_proyek),
  oleh         BIGINT NOT NULL REFERENCES pengguna(id),
  waktu        TIMESTAMPTZ NOT NULL DEFAULT now(),
  alasan       TEXT
);
CREATE INDEX ix_riwayat_penugasan ON riwayat_penugasan (penugasan_id, waktu DESC);
CREATE INDEX ix_riwayat_waktu ON riwayat_penugasan (waktu DESC, id DESC);
-- aturan 10: riwayat hanya bertambah
CREATE FUNCTION tolak_ubah_riwayat() RETURNS trigger LANGUAGE plpgsql AS
$$ BEGIN RAISE EXCEPTION 'riwayat_penugasan hanya bertambah'; END $$;
CREATE TRIGGER trg_riwayat_hanya_tambah BEFORE UPDATE OR DELETE ON riwayat_penugasan
  FOR EACH ROW EXECUTE FUNCTION tolak_ubah_riwayat();

CREATE TABLE preferensi (
  kode_kelompok TEXT NOT NULL REFERENCES kelompok(kode_kelompok),
  kode_proyek   TEXT NOT NULL REFERENCES proyek(kode_proyek),
  peringkat     SMALLINT NOT NULL CHECK (peringkat BETWEEN 1 AND 3),
  PRIMARY KEY (kode_kelompok, kode_proyek),
  UNIQUE (kode_kelompok, peringkat)
);
