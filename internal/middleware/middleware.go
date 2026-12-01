// Package middleware: verifikasi JWT, cek peran, dan penghitung query per permintaan.
package middleware

import (
	"strconv"
	"strings"

	"github.com/Araryarch67/Kapro-backend/internal/database"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/Araryarch67/Kapro-backend/internal/shared/token"
	"github.com/gofiber/fiber/v2"
)

const userKey = "user"

// Auth memverifikasi "Authorization: Bearer <jwt>" dan menyimpan User di context Fiber.
func Auth(issuer token.Issuer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		tok, found := strings.CutPrefix(c.Get(fiber.HeaderAuthorization), "Bearer ")
		if !found {
			return response.ErrUnauthorized
		}
		u, err := issuer.Verify(tok)
		if err != nil {
			return response.ErrUnauthorized
		}
		c.Locals(userKey, u)
		return c.Next()
	}
}

// RequireRole membatasi rute ke peran tertentu (403 AKSES_DITOLAK).
func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		role := CurrentUser(c).Role
		for _, r := range roles {
			if role == r {
				return c.Next()
			}
		}
		return response.ErrForbidden
	}
}

// CurrentUser mengembalikan pengguna dari token yang sudah diverifikasi Auth.
func CurrentUser(c *fiber.Ctx) token.User {
	u, _ := c.Locals(userKey).(token.User)
	return u
}

// QueryCounter mengirim jumlah query SQL per permintaan lewat header X-Query-Count (bukti bebas N+1, T4).
func QueryCounter(c *fiber.Ctx) error {
	ctx, n := database.WithCounter(c.UserContext())
	c.SetUserContext(ctx)
	err := c.Next()
	c.Set("X-Query-Count", strconv.FormatInt(n.Load(), 10))
	return err
}
