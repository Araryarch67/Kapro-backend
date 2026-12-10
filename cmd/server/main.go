package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Araryarch67/Kapro-backend/db"
	"github.com/Araryarch67/Kapro-backend/internal/app"
	"github.com/Araryarch67/Kapro-backend/internal/config"
	"github.com/Araryarch67/Kapro-backend/internal/database"
	"github.com/Araryarch67/Kapro-backend/internal/modules/auth"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	gdb, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("membuka database: ", err)
	}
	migDB := gdb
	if cfg.DatabaseURLUnpooled != "" {
		migDB, err = database.Open(cfg.DatabaseURLUnpooled)
		if err != nil {
			log.Fatal("membuka database migrasi (unpooled): ", err)
		}
	}
	if err := database.Migrate(migDB, db.Migrations, cfg.SeedData); err != nil {
		log.Fatal(err)
	}
	if migDB != gdb {
		if sqlDB, err := migDB.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}
	if cfg.KoordinatorPassword != "" {
		if err := auth.EnsureKoordinator(gdb, cfg.KoordinatorPassword); err != nil {
			log.Fatal("membuat akun koordinator: ", err)
		}
	}
	server := app.New(gdb, app.Options{JWTSecret: cfg.JWTSecret, CORSOrigins: cfg.CORSOrigins, InitialPassword: cfg.InitialPassword})

	go func() {
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
		<-stop
		_ = server.Shutdown()
	}()
	log.Fatal(server.Listen(":" + cfg.Port))
}
