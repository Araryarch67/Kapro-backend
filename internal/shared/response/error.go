package response

import (
	"errors"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type Error struct {
	Status  int
	Code    string
	Message string
	Fields  map[string]string
	Rows    []RowError
}

type RowError struct {
	Line   int    `json:"baris"`
	Reason string `json:"alasan"`
}

func (e *Error) Error() string { return e.Message }

func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && t.Code == e.Code
}

func (e *Error) WithMessage(message string) *Error {
	c := *e
	c.Message = message
	return &c
}

func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func NotFound(code, message string) *Error { return New(http.StatusNotFound, code, message) }
func Conflict(code, message string) *Error { return New(http.StatusConflict, code, message) }

func Validation(message string, fields map[string]string) *Error {
	return &Error{Status: http.StatusUnprocessableEntity, Code: "VALIDASI_GAGAL", Message: message, Fields: fields}
}

func ValidationRows(message string, rows []RowError) *Error {
	return &Error{Status: http.StatusUnprocessableEntity, Code: "VALIDASI_GAGAL", Message: message, Rows: rows}
}

var (
	ErrUnauthorized = New(http.StatusUnauthorized, "TOKEN_TIDAK_VALID", "token tidak ada, rusak, atau kedaluwarsa")
	ErrForbidden    = New(http.StatusForbidden, "AKSES_DITOLAK", "anda tidak berhak mengakses sumber daya ini")
)

var fiberCodes = map[int]string{
	http.StatusNotFound:              "TIDAK_DITEMUKAN",
	http.StatusMethodNotAllowed:      "METODE_TIDAK_DIIZINKAN",
	http.StatusRequestEntityTooLarge: "VALIDASI_GAGAL",
	http.StatusTooManyRequests:       "TERLALU_BANYAK_PERMINTAAN",
}

func ErrorHandler(c *fiber.Ctx, err error) error {
	var e *Error
	if !errors.As(err, &e) {
		var fe *fiber.Error
		if errors.As(err, &fe) {
			code, found := fiberCodes[fe.Code]
			if !found {
				code = "PERMINTAAN_TIDAK_VALID"
			}
			e = New(fe.Code, code, fe.Message)
		} else {
			log.Printf("error %s %s: %v", c.Method(), c.Path(), err)
			e = New(http.StatusInternalServerError, "KESALAHAN_SERVER", "terjadi kesalahan pada server")
		}
	}
	return Fail(c, e)
}

func Fail(c *fiber.Ctx, e *Error) error {
	return c.Status(e.Status).JSON(ErrorBody{Success: false, Status: e.Status, Message: e.Message,
		Error: ErrorDetail{Code: e.Code, Fields: e.Fields, Rows: e.Rows}})
}
