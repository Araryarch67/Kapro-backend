package config

import (
	"errors"
	"log"
	"os"
	"strings"
)

type Config struct {
	Port            string
	DatabaseURL     string
	JWTSecret       []byte
	CORSOrigins     string
	InitialPassword string // kata sandi awal akun hasil impor CSV
}

func Load() (Config, error) {
	c := Config{
		Port:            env("PORT", "8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		JWTSecret:       []byte(os.Getenv("JWT_SECRET")),
		CORSOrigins:     strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS")),
		InitialPassword: os.Getenv("PASSWORD_AWAL"),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL wajib diisi")
	}
	if len(c.JWTSecret) < 32 {
		return c, errors.New("JWT_SECRET wajib diisi, minimal 32 karakter")
	}
	if c.InitialPassword == "" {
		// shortcut: satu kata sandi awal bersama untuk akun impor; tidak ada endpoint ganti sandi (di luar cakupan D3).
		c.InitialPassword = "capstone123"
		log.Println("PERINGATAN: PASSWORD_AWAL kosong, memakai bawaan untuk akun hasil impor")
	}
	return c, nil
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
