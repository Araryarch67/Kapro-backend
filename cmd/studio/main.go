package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	gormstudio "github.com/Araryarch67/gorm-studio-fiber"
	"github.com/Araryarch67/gorm-studio-fiber/sshtunnel"
	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Model khusus Studio agar ER Diagram menampilkan seluruh relasi foreign key sesuai 001_skema.sql.
type studioPengguna struct {
	ID           int64  `gorm:"primaryKey"`
	Username     string
	PasswordHash string
	Peran        string
	Nama         string
}

func (studioPengguna) TableName() string { return "pengguna" }

type studioMitra struct {
	KodeMitra   string `gorm:"primaryKey"`
	Nama        string
	KontakEmail string
	Deskripsi   *string
	Status      string
}

func (studioMitra) TableName() string { return "mitra" }

type studioProyek struct {
	KodeProyek      string `gorm:"primaryKey"`
	KodeMitra       string
	Mitra           studioMitra `gorm:"foreignKey:KodeMitra;references:KodeMitra"`
	Judul           string
	Deskripsi       string
	Teknologi       string
	KuotaKelompok   int16
	Terpakai        int16
	Status          string
	AlasanPenolakan *string
	DibuatPada      time.Time
	DiterbitkanPada *time.Time
}

func (studioProyek) TableName() string { return "proyek" }

type studioKelompok struct {
	KodeKelompok string `gorm:"primaryKey"`
	Nama         string
	Pembimbing   string
}

func (studioKelompok) TableName() string { return "kelompok" }

type studioAnggotaKelompok struct {
	KodeKelompok string         `gorm:"primaryKey"`
	Kelompok     studioKelompok `gorm:"foreignKey:KodeKelompok;references:KodeKelompok"`
	NRP          string         `gorm:"primaryKey"`
	Nama         string
	Angkatan     *int16
}

func (studioAnggotaKelompok) TableName() string { return "anggota_kelompok" }

type studioPenugasan struct {
	ID             int64 `gorm:"primaryKey"`
	KodeKelompok   string
	Kelompok       studioKelompok `gorm:"foreignKey:KodeKelompok;references:KodeKelompok"`
	KodeProyek     string
	Proyek         studioProyek `gorm:"foreignKey:KodeProyek;references:KodeProyek"`
	Status         string
	DitetapkanOleh int64
	Pengguna       studioPengguna `gorm:"foreignKey:DitetapkanOleh;references:ID"`
	Waktu          time.Time
	Alasan         *string
}

func (studioPenugasan) TableName() string { return "penugasan" }

type studioRiwayatPenugasan struct {
	ID             int64 `gorm:"primaryKey"`
	PenugasanID    int64
	Penugasan      studioPenugasan `gorm:"foreignKey:PenugasanID;references:ID"`
	Aksi           string
	DariProyek     *string
	ProyekAsal     *studioProyek `gorm:"foreignKey:DariProyek;references:KodeProyek"`
	KeProyek       *string
	ProyekTujuan   *studioProyek `gorm:"foreignKey:KeProyek;references:KodeProyek"`
	Oleh           int64
	Pengguna       studioPengguna `gorm:"foreignKey:Oleh;references:ID"`
	Waktu          time.Time
	Alasan         *string
}

func (studioRiwayatPenugasan) TableName() string { return "riwayat_penugasan" }

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	home, _ := os.UserHomeDir()
	defaultKey := filepath.Join(home, ".ssh", "capstone_tim-3a")

	sshAddr := flag.String("ssh-addr", envOr("STUDIO_SSH_ADDR", "77.216.195.90:22"), "alamat SSH server")
	sshUser := flag.String("ssh-user", envOr("STUDIO_SSH_USER", "tim-3a"), "user SSH")
	sshKey := flag.String("ssh-key", envOr("STUDIO_SSH_KEY", defaultKey), "path private key SSH")
	remoteDB := flag.String("remote-db", envOr("STUDIO_REMOTE_DB", "127.0.0.1:5505"), "host:port DB di sisi server")
	dbUser := flag.String("db-user", envOr("DB_USER", "capstone"), "user PostgreSQL")
	dbPass := flag.String("db-pass", os.Getenv("DB_PASSWORD"), "password PostgreSQL (atau env DB_PASSWORD)")
	dbName := flag.String("db-name", envOr("DB_NAME", "capstone_m3a"), "nama database PostgreSQL")
	listenAddr := flag.String("addr", envOr("STUDIO_ADDR", "127.0.0.1:5555"), "alamat lokal GORM Studio")
	readOnly := flag.Bool("readonly", false, "mode baca-saja")
	flag.Parse()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		if *dbPass == "" {
			log.Fatal("DB_PASSWORD (atau -db-pass / DATABASE_URL) wajib diisi")
		}
		tunnel, err := sshtunnel.Open(sshtunnel.Config{
			SSHAddr:        *sshAddr,
			User:           *sshUser,
			PrivateKeyPath: *sshKey,
			RemoteAddr:     *remoteDB,
		})
		if err != nil {
			log.Fatalf("gagal membuka SSH tunnel ke %s: %v", *sshAddr, err)
		}
		defer tunnel.Close()
		log.Printf("SSH tunnel aktif: 127.0.0.1:%d -> %s (via %s@%s)", tunnel.LocalPort(), *remoteDB, *sshUser, *sshAddr)
		dsn = fmt.Sprintf("postgres://%s:%s@127.0.0.1:%d/%s?sslmode=disable", *dbUser, *dbPass, tunnel.LocalPort(), *dbName)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("gagal membuka database: %v", err)
	}

	app := fiber.New(fiber.Config{AppName: "KaPro GORM Studio"})
	gormstudio.MustMount(app, db, gormstudio.Config{
		Title:                "KaPro DB Studio",
		DefaultDBName:        "capstone_m3a (VPS)",
		LocalOnly:            true,
		ReadOnly:             *readOnly,
		ReadOnlyTables:       []string{"riwayat_penugasan"},
		MaskColumns:          []string{"password_hash"},
		ExcludeTables:        []string{"schema_migrations"},
		EnableQueryLog:       gormstudio.BoolPtr(true),
		SlowQueryThresholdMs: 100,
		Models: []any{
			&studioPengguna{},
			&studioMitra{},
			&studioProyek{},
			&studioKelompok{},
			&studioAnggotaKelompok{},
			&studioPenugasan{},
			&studioRiwayatPenugasan{},
		},
	})
	log.Printf("GORM Studio berjalan di http://%s/studio", *listenAddr)
	log.Fatal(app.Listen(*listenAddr))
}
