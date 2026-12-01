// Package app merakit aplikasi Fiber: middleware global, /healthz, /openapi.yaml, dan modul di /api/v1.
package app

import (
	"context"
	"net/http"
	"time"

	"github.com/Araryarch67/Kapro-backend/api"
	"github.com/Araryarch67/Kapro-backend/internal/middleware"
	"github.com/Araryarch67/Kapro-backend/internal/modules/auth"
	"github.com/Araryarch67/Kapro-backend/internal/modules/impor"
	"github.com/Araryarch67/Kapro-backend/internal/modules/penugasan"
	"github.com/Araryarch67/Kapro-backend/internal/modules/preferensi"
	"github.com/Araryarch67/Kapro-backend/internal/modules/proyek"
	"github.com/Araryarch67/Kapro-backend/internal/modules/rekap"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/Araryarch67/Kapro-backend/internal/shared/token"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"gorm.io/gorm"
)

type Options struct {
	JWTSecret       []byte
	CORSOrigins     string
	InitialPassword string
	DisableLog      bool // untuk tes
}

type health struct {
	Status string `json:"status"`
}

func New(db *gorm.DB, opt Options) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "KaPro API",
		ErrorHandler: response.ErrorHandler,
		BodyLimit:    6 << 20, // CSV maks. 5 MB + overhead multipart
	})
	app.Use(recover.New())
	if !opt.DisableLog {
		app.Use(logger.New()) // format bawaan tidak mencetak header Authorization
	}
	if opt.CORSOrigins != "" {
		app.Use(cors.New(cors.Config{AllowOrigins: opt.CORSOrigins, AllowHeaders: "Authorization, Content-Type"}))
	}
	app.Use(middleware.QueryCounter)

	// BASE-09: proses hidup dan database terjangkau (batas 2 detik)
	app.Get("/healthz", func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
		defer cancel()
		sqlDB, err := db.DB()
		if err == nil {
			err = sqlDB.PingContext(ctx)
		}
		if err != nil {
			return response.Fail(c, response.New(http.StatusServiceUnavailable, "DATABASE_TIDAK_TERJANGKAU", "database tidak terjangkau"))
		}
		return response.OK(c, "ok", health{Status: "ok"})
	})
	app.Get("/openapi.yaml", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, "application/yaml")
		return c.Send(api.OpenAPI)
	})

	issuer := token.Issuer{Secret: opt.JWTSecret}
	v1 := app.Group("/api/v1")
	auth.Register(v1, db, issuer)

	private := v1.Group("", middleware.Auth(issuer))
	impor.Register(private, db, opt.InitialPassword)
	proyek.Register(private, db)
	penugasan.Register(private, db)
	rekap.Register(private, db)
	preferensi.Register(private, db)
	return app
}
