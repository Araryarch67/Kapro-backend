// Command server menjalankan API KaPro.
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
	if err := database.Migrate(gdb, db.Migrations); err != nil {
		log.Fatal(err)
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
