// Package db menyematkan skrip migrasi agar dapat dijalankan aplikasi (Neon tidak menjalankan initdb).
package db

import "embed"

//go:embed migrations/*.sql
var Migrations embed.FS
