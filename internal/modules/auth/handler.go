package auth

import (
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/gofiber/fiber/v2"
)

type Handler struct{ Service *Service }

// Login: POST /api/v1/auth/login
func (h *Handler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := response.ParseBody(c, &req); err != nil {
		return err
	}
	res, err := h.Service.Login(c.UserContext(), req)
	if err != nil {
		return err
	}
	return response.OK(c, "Login berhasil", res)
}
