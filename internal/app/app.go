package app

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/Araryarch67/Kapro-backend/api"
	"github.com/Araryarch67/Kapro-backend/internal/middleware"
	"github.com/Araryarch67/Kapro-backend/internal/modules/auth"
	"github.com/Araryarch67/Kapro-backend/internal/modules/impor"
	"github.com/Araryarch67/Kapro-backend/internal/modules/penugasan"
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
	DisableLog      bool
	LogOutput       io.Writer
}

type dbHealth struct {
	Status    string `json:"status"`
	LatencyMs int64  `json:"latency_ms"`
}

type health struct {
	Status        string   `json:"status"`
	Database      dbHealth `json:"database"`
	UptimeSeconds int64    `json:"uptime_seconds"`
	Timestamp     string   `json:"timestamp"`
}

func New(db *gorm.DB, opt Options) *fiber.App {
	startedAt := time.Now()
	app := fiber.New(fiber.Config{
		AppName:      "KaPro API",
		ErrorHandler: response.ErrorHandler,
		BodyLimit:    6 << 20,
	})
	app.Use(recover.New())
	if !opt.DisableLog {
		app.Use(logger.New(logger.Config{Output: opt.LogOutput}))
	}
	if opt.CORSOrigins != "" {
		app.Use(cors.New(cors.Config{AllowOrigins: opt.CORSOrigins, AllowHeaders: "Authorization, Content-Type"}))
	}
	app.Use(middleware.QueryCounter)

	app.Get("/healthz", func(c *fiber.Ctx) error {
		start := time.Now()
		ctx, cancel := context.WithTimeout(c.UserContext(), 5*time.Second)
		defer cancel()
		sqlDB, err := db.DB()
		if err == nil {
			err = sqlDB.PingContext(ctx)
		}
		if err != nil {
			return c.Status(http.StatusServiceUnavailable).JSON(response.ErrorBody{
				Success: false,
				Status:  http.StatusServiceUnavailable,
				Message: "Database tidak dapat dijangkau",
				Error:   response.ErrorDetail{Code: "DATABASE_TIDAK_TERSEDIA"},
			})
		}
		return response.OK(c, "Layanan sehat", health{
			Status:        "ok",
			Database:      dbHealth{Status: "ok", LatencyMs: time.Since(start).Milliseconds()},
			UptimeSeconds: int64(time.Since(startedAt).Seconds()),
			Timestamp:     time.Now().Format(time.RFC3339),
		})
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
	return app
}
