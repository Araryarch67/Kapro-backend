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

func CurrentUser(c *fiber.Ctx) token.User {
	u, _ := c.Locals(userKey).(token.User)
	return u
}

func QueryCounter(c *fiber.Ctx) error {
	ctx, n := database.WithCounter(c.UserContext())
	c.SetUserContext(ctx)
	err := c.Next()
	c.Set("X-Query-Count", strconv.FormatInt(n.Load(), 10))
	return err
}
