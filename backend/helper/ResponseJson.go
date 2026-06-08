package helper

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Rule    string `json:"rule,omitempty"`
}

type Response struct {
	Success   bool        `json:"success"`
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Errors    interface{} `json:"errors,omitempty"`
	RequestID string      `json:"request_id,omitempty"`
	Path      string      `json:"path,omitempty"`
}

func requestID(ctx *fiber.Ctx) string {
	if v := ctx.Locals("requestid"); v != nil {
		return fmt.Sprint(v)
	}
	return ctx.Get("X-Request-ID")
}

// SUCCESS RESPONSE
func Success(ctx *fiber.Ctx, code int, message string, data interface{}) error {
	return ctx.Status(code).JSON(Response{
		Success:   true,
		Code:      code,
		Message:   message,
		Data:      data,
		RequestID: requestID(ctx),
		Path:      ctx.Path(),
	})
}

// ERROR RESPONSE
func Error(ctx *fiber.Ctx, code int, message string) error {
	return ErrorWithDetails(ctx, code, message, nil)
}

func ErrorWithDetails(ctx *fiber.Ctx, code int, message string, details interface{}) error {
	if strings.TrimSpace(message) == "" {
		message = defaultErrorMessage(code)
	}
	return ctx.Status(code).JSON(Response{
		Success:   false,
		Code:      code,
		Message:   message,
		Errors:    details,
		RequestID: requestID(ctx),
		Path:      ctx.Path(),
	})
}

func ValidationError(ctx *fiber.Ctx, errors []FieldError) error {
	return ErrorWithDetails(ctx, fiber.StatusBadRequest, "Validasi gagal. Periksa kembali data yang dikirim.", errors)
}

func NotFound(ctx *fiber.Ctx, entity string) error {
	if strings.TrimSpace(entity) == "" {
		entity = "Data"
	}
	return Error(ctx, fiber.StatusNotFound, entity+" tidak ditemukan atau tidak tersedia untuk akses Anda.")
}

func defaultErrorMessage(code int) string {
	switch code {
	case fiber.StatusBadRequest:
		return "Permintaan tidak valid. Periksa kembali data yang dikirim."
	case fiber.StatusUnauthorized:
		return "Sesi tidak valid atau sudah berakhir. Silakan login ulang."
	case fiber.StatusForbidden:
		return "Anda tidak memiliki akses untuk menjalankan aksi ini."
	case fiber.StatusNotFound:
		return "Data tidak ditemukan."
	case fiber.StatusConflict:
		return "Data bentrok dengan data yang sudah ada."
	case fiber.StatusPaymentRequired:
		return "Paket langganan tidak mencukupi untuk aksi ini."
	default:
		return "Terjadi kesalahan pada server. Silakan coba lagi."
	}
}
