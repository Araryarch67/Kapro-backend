// Package database membuka koneksi GORM (pgx) ke PostgreSQL/Neon, menjalankan migrasi SQL berurutan,
// dan menghitung jumlah query per permintaan (bukti bebas N+1 untuk T4).
package database

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"sort"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ctxKey struct{}

// WithCounter memasang penghitung query pada context permintaan.
func WithCounter(ctx context.Context) (context.Context, *atomic.Int64) {
	c := new(atomic.Int64)
	return context.WithValue(ctx, ctxKey{}, c), c
}

type tracer struct{}

func (tracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, d pgx.TraceQueryStartData) context.Context {
	if c, ok := ctx.Value(ctxKey{}).(*atomic.Int64); ok && !isTxControl(d.SQL) {
		c.Add(1)
	}
	return ctx
}
func (tracer) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func isTxControl(s string) bool {
	switch s {
	case "begin", "commit", "rollback", "BEGIN", "COMMIT", "ROLLBACK":
		return true
	}
	return false
}

func Open(url string) (*gorm.DB, error) {
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.Tracer = tracer{}
	// Tanpa prepared statement tersimpan: aman untuk endpoint pooled Neon (PgBouncer mode transaksi).
	cfg.DefaultQueryExecMode = pgx.QueryExecModeExec
	sqlDB := stdlib.OpenDB(*cfg)
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	return gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger:                 logger.Default.LogMode(logger.Silent), // error 500 dicatat oleh response.ErrorHandler
		SkipDefaultTransaction: true,
	})
}

// Migrate menjalankan *.sql yang belum pernah dijalankan, berurutan menurut nama berkas, masing-masing dalam satu transaksi.
func Migrate(db *gorm.DB, fsys fs.FS) error {
	if err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (versi TEXT PRIMARY KEY, waktu TIMESTAMPTZ NOT NULL DEFAULT now())`).Error; err != nil {
		return err
	}
	files, err := fs.Glob(fsys, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		var n int64
		if err := db.Raw(`SELECT count(*) FROM schema_migrations WHERE versi = ?`, f).Scan(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		sqlText, err := fs.ReadFile(fsys, f)
		if err != nil {
			return err
		}
		err = db.Transaction(func(tx *gorm.DB) error {
			// Tanpa argumen agar dikirim lewat simple protocol (boleh banyak pernyataan sekaligus).
			if err := tx.Exec(string(sqlText)).Error; err != nil {
				return err
			}
			return tx.Exec(`INSERT INTO schema_migrations (versi) VALUES (?)`, f).Error
		})
		if err != nil {
			return fmt.Errorf("migrasi %s: %w", f, err)
		}
		log.Println("migrasi dijalankan:", f)
	}
	return nil
}

// PgCode mengembalikan kode SQLSTATE PostgreSQL (mis. 23505) atau "".
func PgCode(err error) string {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return pg.Code
	}
	return ""
}
