// Package response adalah envelope JSON yang dipakai semua modul.
//
//	sukses: {"success": true,  "status": 200, "message": "...", "data": {...}, "meta": {"pagination": {...}}}
//	gagal:  {"success": false, "status": 409, "message": "...", "error": {"code": "KUOTA_HABIS", "fields": {...}, "rows": [...]}}
package response

import (
	"net/http"

	"github.com/Araryarch67/Kapro-backend/internal/shared/pagination"
	"github.com/gofiber/fiber/v2"
)

type Body[T any] struct {
	Success bool   `json:"success"`
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    T      `json:"data"`
	Meta    *Meta  `json:"meta,omitempty"`
}

type Meta struct {
	Pagination *pagination.Page `json:"pagination,omitempty"`
}

type ErrorBody struct {
	Success bool        `json:"success"`
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Error   ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code   string            `json:"code"`
	Fields map[string]string `json:"fields,omitempty"`
	Rows   []RowError        `json:"rows,omitempty"`
}

func write[T any](c *fiber.Ctx, status int, message string, data T, meta *Meta) error {
	return c.Status(status).JSON(Body[T]{Success: true, Status: status, Message: message, Data: data, Meta: meta})
}

// OK membalas 200 dengan data.
func OK[T any](c *fiber.Ctx, message string, data T) error {
	return write(c, http.StatusOK, message, data, nil)
}

// Created membalas 201 dengan data.
func Created[T any](c *fiber.Ctx, message string, data T) error {
	return write(c, http.StatusCreated, message, data, nil)
}

// List membalas 200 dengan daftar dan meta paginasi.
func List[T any](c *fiber.Ctx, message string, data []T, page *pagination.Page) error {
	return write(c, http.StatusOK, message, data, &Meta{Pagination: page})
}

// ParseBody membaca body JSON ke v; body rusak → 422 VALIDASI_GAGAL.
func ParseBody[T any](c *fiber.Ctx, v *T) error {
	if err := c.BodyParser(v); err != nil {
		return Validation("Body JSON tidak valid", map[string]string{"body": err.Error()})
	}
	return nil
}
