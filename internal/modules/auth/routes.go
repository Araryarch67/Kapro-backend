package auth

import (
	"strings"
	"time"

	"github.com/Araryarch67/Kapro-backend/internal/shared/token"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"gorm.io/gorm"
)

// Register memasang rute publik modul auth pada router /api/v1.
func Register(public fiber.Router, db *gorm.DB, issuer token.Issuer) {
	h := &Handler{Service: &Service{DB: db, Issuer: issuer}}
	// 5 percobaan login gagal per menit per IP + username → 429
	public.Post("/auth/login", limiter.New(limiter.Config{
		Max: 5, Expiration: time.Minute, SkipSuccessfulRequests: true,
		KeyGenerator: func(c *fiber.Ctx) string {
			var req LoginRequest
			_ = c.BodyParser(&req)
			return c.IP() + "|" + strings.ToLower(req.Username)
		},
		LimitReached: func(*fiber.Ctx) error {
			return fiber.NewError(fiber.StatusTooManyRequests, "terlalu banyak percobaan login, coba lagi nanti")
		},
	}), h.Login)
}
