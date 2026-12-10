package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	Port                string
	DatabaseURL         string
	DatabaseURLUnpooled string
	JWTSecret           []byte
	CORSOrigins         string
	// shortcut: satu kata sandi awal untuk semua akun impor, belum ada ganti sandi; tambahkan bila dipakai di luar demo.
	InitialPassword string

	KoordinatorPassword string
	SeedData            bool
}

func Load() (Config, error) {
	c := Config{
		Port:                env("PORT", "8080"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		DatabaseURLUnpooled: os.Getenv("DATABASE_URL_UNPOOLED"),
		JWTSecret:           []byte(os.Getenv("JWT_SECRET")),
		CORSOrigins:         strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS")),
		InitialPassword:     os.Getenv("PASSWORD_AWAL"),
		KoordinatorPassword: os.Getenv("KOORDINATOR_PASSWORD"),
		SeedData:            os.Getenv("SEED_DATA") == "true",
	}
	switch {
	case c.DatabaseURL == "":
		return c, errors.New("DATABASE_URL wajib diisi")
	case len(c.JWTSecret) < 32:
		return c, errors.New("JWT_SECRET wajib diisi, minimal 32 karakter")
	case len(c.InitialPassword) < 8:
		return c, errors.New("PASSWORD_AWAL wajib diisi, minimal 8 karakter")
	case c.KoordinatorPassword != "" && len(c.KoordinatorPassword) < 12:
		return c, errors.New("KOORDINATOR_PASSWORD minimal 12 karakter")
	}
	return c, nil
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
