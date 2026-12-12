package database

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"path"
	"sort"
	"strings"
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

	cfg.DefaultQueryExecMode = pgx.QueryExecModeExec
	sqlDB := stdlib.OpenDB(*cfg)
	sqlDB.SetMaxOpenConns(20)
	// Idle = open: koneksi ke Neon tidak dibuka-tutup tiap lonjakan (handshake TLS ~300 ms merusak p95).
	sqlDB.SetMaxIdleConns(20)
	sqlDB.SetConnMaxIdleTime(2 * time.Minute)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	return gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger:                 logger.Default.LogMode(logger.Silent),
		SkipDefaultTransaction: true,
	})
}

func Migrate(db *gorm.DB, fsys fs.FS, withSeed bool) error {
	return db.Connection(func(conn *gorm.DB) error {
		if err := conn.Exec(`SELECT pg_advisory_lock(?)`, migrationLockID).Error; err != nil {
			return err
		}
		defer conn.Exec(`SELECT pg_advisory_unlock(?)`, migrationLockID)
		return migrate(conn, fsys, withSeed)
	})
}

const migrationLockID = 3105

func migrate(db *gorm.DB, fsys fs.FS, withSeed bool) error {
	if err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (versi TEXT PRIMARY KEY, waktu TIMESTAMPTZ NOT NULL DEFAULT now())`).Error; err != nil {
		return err
	}
	files, err := fs.Glob(fsys, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		if !withSeed && strings.HasPrefix(path.Base(f), "9") {
			continue
		}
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

func PgCode(err error) string {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return pg.Code
	}
	return ""
}
